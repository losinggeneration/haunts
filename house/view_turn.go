package house

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
)

// The art was drawn looking at the house from its corner at low x and y,
// towards high x and y.  A turn is how many quarter turns the view has been
// rotated from there.  Only the two walls at the back of a room are drawn,
// so which walls those are changes with the turn.

// roomCorners are a room's corners in the order its wall texture wraps
// around them, starting where the wall seen without a turn starts.
func roomCorners(dx, dy float32) [4][2]float32 {
	return [4][2]float32{{0, dy}, {dx, dy}, {dx, 0}, {0, 0}}
}

// wallU returns the u-texcoords of the corners on the left, at the back and
// on the right of a room for turn.  The wall texture is drawn to cover the
// two back walls of the unturned view, so it spans dx+dy cells, and each
// wall gets the stretch of it that is as far around the room as the wall
// is, going on past 1 where the texture repeats.  That way a wall shows the
// same part of the texture whichever way the view is turned.
func wallU(dx, dy float32, turn int) (ul, ub, ur float32) {
	sides := [4]float32{dx, dy, dx, dy} // the walls from roomCorners[i]
	var start float32
	for i := range turn % 4 {
		start += sides[i]
	}
	s := dx + dy
	ul = start / s
	ub = ul + sides[turn%4]/s
	ur = ub + sides[(turn+1)%4]/s
	return ul, ub, ur
}

// wallFacings are the walls from roomCorners[i] to roomCorners[i+1].
var wallFacings = [4]WallFacing{FarLeft, FarRight, NearRight, NearLeft}

// backWalls returns the walls at the back of a room for turn, the one on
// the left of the screen first.
func backWalls(turn int) (left, right WallFacing) {
	return wallFacings[turn%4], wallFacings[(turn+1)%4]
}

// isBackWall returns true if the wall facing f is drawn for turn.
func isBackWall(turn int, f WallFacing) bool {
	left, right := backWalls(turn)
	return f == left || f == right
}

// toView moves a rectangle on the board to where it is in the turned view,
// with its back corner at high x and y again, so that sorting and fading
// can work as if there was no turn.
func toView(turn, x, y, dx, dy int) (int, int, int, int) {
	for range turn % 4 {
		x, y, dx, dy = -(y + dy), x, dy, dx
	}
	return x, y, dx, dy
}

// PointToView is toView for a point, or for a direction on the board.
func PointToView(turn int, x, y float32) (float32, float32) {
	for range turn % 4 {
		x, y = -y, x
	}
	return x, y
}

// turnedRect is a RectObject as it is in the turned view.
type turnedRect struct {
	RectObject
	turn int
}

func (t turnedRect) Pos() (int, int) {
	x, y := t.RectObject.Pos()
	dx, dy := t.RectObject.Dims()
	x, y, _, _ = toView(t.turn, x, y, dx, dy)
	return x, y
}

func (t turnedRect) Dims() (int, int) {
	x, y := t.RectObject.Pos()
	dx, dy := t.RectObject.Dims()
	_, _, dx, dy = toView(t.turn, x, y, dx, dy)
	return dx, dy
}

// orderTurned is OrderRectObjects for the turned view.
func orderTurned(ros []RectObject, turn int) []RectObject {
	if turn%4 == 0 {
		return OrderRectObjects(ros)
	}
	turned := make([]RectObject, len(ros))
	for i, r := range ros {
		turned[i] = turnedRect{r, turn}
	}
	ordered := OrderRectObjects(turned)
	out := make([]RectObject, len(ordered))
	for i, r := range ordered {
		out[i] = r.(turnedRect).RectObject
	}
	return out
}

// onFloor is the floor, for the functions below that take a wall or the
// floor.
const onFloor WallFacing = -1

// surfaceOf returns what a point in a room's wall texture space is on.  The
// walls are folded down flat around the floor: past dy is up the far left
// wall, past dx up the far right one, and below 0 up the near ones.
func surfaceOf(x, y, dx, dy float32) WallFacing {
	switch {
	case x > dx:
		return FarRight
	case y > dy:
		return FarLeft
	case x < 0:
		return NearLeft
	case y < 0:
		return NearRight
	}
	return onFloor
}

// fold puts a point in wall texture space where it is in the room.  Up is
// negative z, the way the walls are drawn.
func fold(x, y, dx, dy float32) mgl32.Vec3 {
	return foldOn(surfaceOf(x, y, dx, dy), x, y, dx, dy)
}

// foldOn is fold for a point known to be on s.
func foldOn(s WallFacing, x, y, dx, dy float32) mgl32.Vec3 {
	switch s {
	case FarRight:
		return mgl32.Vec3{dx, y, dx - x}
	case FarLeft:
		return mgl32.Vec3{x, dy, dy - y}
	case NearLeft:
		return mgl32.Vec3{0, y, x}
	case NearRight:
		return mgl32.Vec3{x, 0, y}
	}
	return mgl32.Vec3{x, y, 0}
}

// unfold is fold the other way round, for a point p on s.
func unfold(s WallFacing, p mgl32.Vec3, dx, dy float32) mgl32.Vec2 {
	switch s {
	case FarRight:
		return mgl32.Vec2{dx - p.Z(), p.Y()}
	case FarLeft:
		return mgl32.Vec2{p.X(), dy - p.Z()}
	case NearLeft:
		return mgl32.Vec2{p.Z(), p.Y()}
	case NearRight:
		return mgl32.Vec2{p.X(), p.Z()}
	}
	return p.Vec2()
}

// surfacePlane returns which axis is fixed on s and where.
func surfacePlane(s WallFacing, dx, dy float32) (axis int, at float32) {
	switch s {
	case FarRight:
		return 0, dx
	case FarLeft:
		return 1, dy
	case NearLeft:
		return 0, 0
	case NearRight:
		return 1, 0
	}
	return 2, 0
}

// clampTo keeps p in wall texture space on s: inside the room for the floor,
// and between the corners for a wall.
func clampTo(s WallFacing, p mgl32.Vec2, dx, dy float32) mgl32.Vec2 {
	x, y := p.Elem()
	switch s {
	case FarLeft, NearRight:
		x = clamp(x, 0, dx)
	case FarRight, NearLeft:
		y = clamp(y, 0, dy)
	default:
		x, y = clamp(x, 0, dx), clamp(y, 0, dy)
	}
	return mgl32.Vec2{x, y}
}

// uprightOn returns how far to turn a wall texture on s so it stands up on
// it, since up each wall is a different way in wall texture space.
func uprightOn(s WallFacing) float32 {
	switch s {
	case FarRight:
		return -math.Pi / 2
	case NearRight:
		return math.Pi
	case NearLeft:
		return math.Pi / 2
	}
	return 0
}
