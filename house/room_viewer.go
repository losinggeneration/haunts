package house

import (
	"math"

	"github.com/MobRulesGames/haunts/gin"
	"github.com/MobRulesGames/haunts/gui"
	"github.com/go-gl/gl/v2.1/gl"
	"github.com/go-gl/mathgl/mgl32"
)

type RectObject interface {
	// Position in board coordinates
	Pos() (int, int)

	// Dimensions in board coordinates
	Dims() (int, int)
}

type FloorDrawer interface {
	// Draws stuff on the floor.  This will be called after the floor and all
	// textures on it have been drawn, but before furniture has been drawn.
	RenderOnFloor()

	RectObject
}

type Drawable interface {
	RectObject
	FPos() (float64, float64)
	Render(pos mgl32.Vec2, width float32)
	Color() (r, g, b, a byte)
}

type editMode int

const (
	editNothing editMode = iota
	editFurniture
	editWallTextures
	editCells
)

type RoomViewer struct {
	gui.Childless
	gui.EmbeddedWidget
	gui.BasicZone
	gui.NonFocuser
	gui.NonResponder
	gui.NonThinker

	room *Room

	// In case the size of the room changes we will need to update the matrices
	size RoomSize

	// All events received by the viewer are passed to the handler
	handler gin.EventHandler

	// Focus, in map coordinates
	fx, fy float32

	// Mouse position, in board coordinates
	mx, my int

	// The viewing angle, 0 means the map is viewed head-on, 90 means the map is viewed
	// on its edge (i.e. it would not be visible)
	angle float32

	// Zoom factor, 1.0 is standard
	zoom float32

	// How many quarter turns the view is from the way the art was drawn.
	turn int

	// The modelview matrix that is sent to opengl.  Updated any time focus,
	// zoom, viewing angle or turn changes
	mat mgl32.Mat4

	// Inverse of mat
	imat mgl32.Mat4

	Temp struct {
		Furniture   *Furniture
		WallTexture *WallTexture
	}

	// This tells us what to highlight based on the mouse position
	edit_mode editMode
}

func (rv *RoomViewer) SetEditMode(mode editMode) {
	rv.edit_mode = mode
}

func (rv *RoomViewer) String() string {
	return "viewer"
}

func MakeRoomViewer(room *roomDef, angle float32) *RoomViewer {
	var rv RoomViewer
	rv.EmbeddedWidget = &gui.BasicWidget{CoreWidget: &rv}
	rv.room = &Room{roomDef: room}
	rv.angle = angle
	rv.Zoom(1)
	rv.center()
	rv.Request_dims.Dx = 100
	rv.Request_dims.Dy = 100
	rv.Ex = true
	rv.Ey = true

	return &rv
}

func (rv *RoomViewer) AdjAngle(ang float32) {
	rv.angle = ang
	rv.makeMat()
}

func (rv *RoomViewer) Drag(dx, dy float64) {
	rv.fx, rv.fy = dragFocus(rv.mat, rv.imat, rv.Render_region, rv.fx, rv.fy, dx, dy).Elem()
	rv.makeMat()
}

// dragFocus moves the focus so the floor follows the mouse: the board point
// dx, dy window pixels from the middle of region becomes the new focus, so
// whatever was under the mouse stays under it at any zoom, tilt or turn.
func dragFocus(floor, ifloor mgl32.Mat4, region gui.Region, fx, fy float32, dx, dy float64) mgl32.Vec2 {
	toBoard := func(x, y float32) mgl32.Vec2 {
		z := d2p(floor, mgl32.Vec3{x, y, 0}, mgl32.Vec3{0, 0, 1})
		return ifloor.Mul4x1(mgl32.Vec4{x, y, z, 1}).Vec2()
	}
	cx, cy := float32(region.X)+float32(region.Dx)/2, float32(region.Y)+float32(region.Dy)/2
	moved := toBoard(cx+float32(dx), cy+float32(dy)).Sub(toBoard(cx, cy))
	return mgl32.Vec2{fx, fy}.Add(moved)
}

// center looks at the middle of the room.
func (rv *RoomViewer) center() {
	rv.size = rv.room.Size
	rv.fx = float32(rv.size.Dx) / 2
	rv.fy = float32(rv.size.Dy) / 2
	rv.makeMat()
}

func (rv *RoomViewer) makeMat() {
	rv.mat, rv.imat = makeRoomMats(rv.Render_region, rv.fx, rv.fy, rv.angle, rv.zoom, rv.turn)
}

// Turn turns the view a quarter turn.
func (rv *RoomViewer) Turn() {
	rv.turn = (rv.turn + 1) % 4
	rv.makeMat()
}

// makeRoomMats makes the matrix that puts the floor on the screen, and its
// inverse, looking at focus from angle degrees above the floor, turned by
// turn quarter turns.  The walls are drawn with it too, with up being
// negative z.
func makeRoomMats(region gui.Region, focusx, focusy, angle, zoom float32, turn int) (floor, ifloor mgl32.Mat4) {
	// The board is turned 45 degrees, plus any quarter turns, and then tilted
	// away from the viewer around the window's x axis.
	floor = mgl32.Translate3D(float32(region.Dx/2+region.X), float32(region.Dy/2+region.Y), 0).
		Mul4(mgl32.HomogRotate3D(-mgl32.DegToRad(angle), mgl32.Vec3{-1, 0, 0})).
		Mul4(mgl32.HomogRotate3DZ(mgl32.DegToRad(45 + 90*float32(turn%4)))).
		Mul4(mgl32.Scale3D(zoom, zoom, zoom)).
		// Move the viewer so that the focus is at the origin, and hence becomes
		// centered in the window
		Mul4(mgl32.Translate3D(-focusx, -focusy, 0))
	return floor, floor.Inv()
}

// Transforms a cursor position in window coordinates to board coordinates.
func (rv *RoomViewer) WindowToBoard(wx, wy int) (float32, float32) {
	return rv.WindowToBoardf(float32(wx), float32(wy))
}

// WindowToBoardf returns what is under the window point wx, wy, the floor or
// one of the walls at the back, in wall texture space (see surfaceOf).
func (rv *RoomViewer) WindowToBoardf(wx, wy float32) (float32, float32) {
	left, right := backWalls(rv.turn)
	var hit mgl32.Vec2
	var on WallFacing
	nearest := float32(math.Inf(1))
	for _, s := range []WallFacing{onFloor, left, right} {
		if p, depth := rv.pointOn(wx, wy, s); depth < nearest {
			hit, on, nearest = p, s, depth
		}
	}
	return clampTo(on, hit, float32(rv.room.Size.Dx), float32(rv.room.Size.Dy)).Elem()
}

// pointOn returns where the window point wx, wy is on s, in wall texture
// space, and how far into the window it is, nearer being smaller.
func (rv *RoomViewer) pointOn(wx, wy float32, s WallFacing) (p mgl32.Vec2, depth float32) {
	dx, dy := float32(rv.room.Size.Dx), float32(rv.room.Size.Dy)
	axis, at := surfacePlane(s, dx, dy)
	// Going into the window from wx, wy moves along ray on the board.
	start := rv.imat.Mul4x1(mgl32.Vec4{wx, wy, 0, 1}).Vec3()
	ray := rv.imat.Col(2).Vec3()
	if ray[axis] == 0 {
		return mgl32.Vec2{}, float32(math.Inf(1))
	}
	depth = (at - start[axis]) / ray[axis]
	return unfold(s, start.Add(ray.Mul(depth)), dx, dy), depth
}

func (rv *RoomViewer) BoardToWindow(bx, by float32) (int, int) {
	x, y := rv.BoardToWindowf(bx, by)
	return int(x), int(y)
}

// BoardToWindowf is WindowToBoardf the other way round.
func (rv *RoomViewer) BoardToWindowf(bx, by float32) (float32, float32) {
	p := fold(bx, by, float32(rv.room.Size.Dx), float32(rv.room.Size.Dy))
	return rv.mat.Mul4x1(p.Vec4(1)).Vec2().Elem()
}

// d2p returns how far along ray you have to go from point to hit the xy plane
// of mat.
func d2p(mat mgl32.Mat4, point, ray mgl32.Vec3) float32 {
	normal := mat.Col(2).Vec3().Normalize()
	dist := mat.Col(3).Vec3().Sub(point).Dot(normal)
	return dist / normal.Dot(ray.Normalize())
}

func clamp(f, min, max float32) float32 {
	if f < min {
		return min
	}
	if f > max {
		return max
	}
	return f
}

// Changes the current zoom from e^(zoom) to e^(zoom+dz)
func (rv *RoomViewer) Zoom(dz float64) {
	if dz == 0 {
		return
	}
	exp := math.Log(float64(rv.zoom)) + dz
	exp = float64(clamp(float32(exp), 2.5, 5.0))
	rv.zoom = float32(math.Exp(exp))
	rv.makeMat()
}

func (rv *RoomViewer) Draw(region gui.Region) {
	region.PushClipPlanes()
	defer region.PopClipPlanes()

	if rv.Render_region.X != region.X || rv.Render_region.Y != region.Y || rv.Render_region.Dx != region.Dx || rv.Render_region.Dy != region.Dy {
		rv.Render_region = region
		rv.makeMat()
	}

	gl.MatrixMode(gl.MODELVIEW)
	gl.PushMatrix()
	defer gl.PopMatrix()
	gl.LoadIdentity()
	gl.MultMatrixf(&rv.mat[0])

	rv.room.setupGlStuff(rv.turn)
	rv.room.wall_alpha = [4]byte{255, 255, 255, 255}
	rv.room.render(rv.mat, rv.zoom, rv.turn, 255, nil, nil, nil)
}

func (rv *RoomViewer) SetEventHandler(handler gin.EventHandler) {
	rv.handler = handler
}

func (rv *RoomViewer) Think(*gui.Gui, int64) {
	if rv.size != rv.room.Size {
		rv.center()
	}
	mx, my := rv.WindowToBoard(gin.In().GetCursor("Mouse").Point())
	rv.mx = int(mx)
	rv.my = int(my)
}
