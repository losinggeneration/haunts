package house

import (
	"unsafe"

	"github.com/MobRulesGames/haunts/base"
	"github.com/MobRulesGames/haunts/texture"
	"github.com/go-gl/gl/v2.1/gl"
	"github.com/go-gl/mathgl/mgl32"
)

func MakeWallTexture(name string) *WallTexture {
	wt := WallTexture{Defname: name}
	wt.Load()
	return &wt
}

func GetAllWallTextureNames() []string {
	return base.GetAllNamesInRegistry("wall_textures")
}

func LoadAllWallTexturesInDir(dir string) {
	base.RemoveRegistry("wall_textures")
	base.RegisterRegistry("wall_textures", make(map[string]*wallTextureDef))
	base.RegisterAllObjectsInDir("wall_textures", dir, ".json", "json")
}

func (wt *WallTexture) Load() {
	base.GetObject("wall_textures", wt)
}

type wallTextureGlIds struct {
	vbuffer uint32

	floor_buffer uint32
	floor_count  int32

	// The pieces on each wall, by WallFacing.
	walls [4]struct {
		buffer uint32
		count  int32
	}
}

type wallTextureState struct {
	// for tracking whether the buffers are dirty
	x, y, rot float32
	flip      bool
	room      struct {
		x, y, dx, dy int
	}
}

type WallTexture struct {
	Defname string
	*wallTextureDef

	// Position of the texture in floor coordinates.  Past the edges of the
	// floor it is on a wall, see surfaceOf.  It should not be past two edges at
	// once.
	X, Y float32
	Rot  float32

	// Whether or not to flip the texture about one of its axes
	Flip bool

	// If this is currently being dragged around it will be marked as temporary
	// so that it will be drawn differently
	temporary bool
}

type wallTextureDef struct {
	// Name of this texture as it appears in the editor, should be unique among
	// all WallTextures
	Name string

	Texture texture.Object
}

func (wt *WallTexture) Color() (r, g, b, a byte) {
	if wt.temporary {
		return 127, 127, 255, 200
	}
	return 255, 255, 255, 255
}

func (wt *WallTexture) Render() {
	dx2 := float32(wt.Texture.Data().Dx()) / 100 / 2
	dy2 := float32(wt.Texture.Data().Dy()) / 100 / 2
	wt.Texture.Data().RenderAdvanced(float64(wt.X-dx2), float64(wt.Y-dy2), float64(2*dx2), float64(2*dy2), float64(wt.Rot), wt.Flip)
}

func (wt *WallTexture) setupGlStuff(x, y, dx, dy int, gl_ids *wallTextureGlIds) {
	if gl_ids.vbuffer != 0 {
		gl.DeleteBuffers(1, &gl_ids.vbuffer)
		gl.DeleteBuffers(1, &gl_ids.floor_buffer)
		for i := range gl_ids.walls {
			gl.DeleteBuffers(1, &gl_ids.walls[i].buffer)
		}
		*gl_ids = wallTextureGlIds{}
	}

	// All vertices for the walls and the floor will go here and get sent to
	// opengl all at once
	var vs []roomVertex

	// Conveniently casted values
	frx := float32(x)
	fry := float32(y)
	frdx := float32(dx)
	frdy := float32(dy)
	tdx := float32(wt.Texture.Data().Dx()) / 100
	tdy := float32(wt.Texture.Data().Dy()) / 100

	// The texture as it lies on the surface it is on, and the way back.
	surface := mgl32.Translate2D(wt.X, wt.Y).Mul3(mgl32.HomogRotate2D(wt.Rot + uprightOn(surfaceOf(wt.X, wt.Y, frdx, frdy))))
	if wt.Flip {
		surface = surface.Mul3(mgl32.Scale2D(-1, 1))
	}
	isurface := surface.Inv()
	quad := poly{
		{-tdx / 2, -tdy / 2},
		{-tdx / 2, tdy / 2},
		{tdx / 2, tdy / 2},
		{tdx / 2, -tdy / 2},
	}
	for i := range quad {
		quad[i] = surface.Mul3x1(quad[i].Vec3(1)).Vec2()
	}

	// The edges of the floor, the texture gets clipped to these.  Going
	// backwards along one keeps what is past it, on the wall.
	xmin := seg{mgl32.Vec2{0, 0}, mgl32.Vec2{0, frdy}}
	ymax := seg{mgl32.Vec2{0, frdy}, mgl32.Vec2{frdx, frdy}}
	xmax := seg{mgl32.Vec2{frdx, frdy}, mgl32.Vec2{frdx, 0}}
	ymin := seg{mgl32.Vec2{frdx, 0}, mgl32.Vec2{0, 0}}
	back := func(s seg) seg { return seg{s.b, s.a} }

	// add puts the part of the texture on surface on, inside edges, into vs
	// and returns the index buffer for it.
	add := func(on WallFacing, edges ...seg) (buffer uint32, count int32) {
		p := quad.clip(edges...)
		if len(p) < 3 {
			return 0, 0
		}
		var is []uint16
		for i := 1; i < len(p)-1; i++ {
			is = append(is, uint16(len(vs)), uint16(len(vs)+i), uint16(len(vs)+i+1))
		}
		gl.GenBuffers(1, &buffer)
		gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, buffer)
		gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, int(unsafe.Sizeof(is[0]))*len(is), unsafe.Pointer(&is[0]), gl.STATIC_DRAW)

		for _, v := range p {
			uv := isurface.Mul3x1(v.Vec3(1)).Vec2()
			b := foldOn(on, v.X(), v.Y(), frdx, frdy)
			// Light a wall by the cells along it.
			lx, ly := b.X(), b.Y()
			switch on {
			case FarLeft:
				ly = frdy - 0.5
			case FarRight:
				lx = frdx - 0.5
			case NearRight:
				ly = 0.5
			case NearLeft:
				lx = 0.5
			}
			vs = append(vs, roomVertex{
				x:     b.X(),
				y:     b.Y(),
				z:     b.Z(),
				u:     uv.X()/tdx + 0.5,
				v:     -(uv.Y()/tdy + 0.5),
				los_u: (fry + ly) / LosTextureSize,
				los_v: (frx + lx) / LosTextureSize,
			})
		}
		return buffer, int32(len(is))
	}

	gl_ids.floor_buffer, gl_ids.floor_count = add(onFloor, xmin, ymax, xmax, ymin)
	walls := [4][]seg{
		FarLeft:   {xmin, back(ymax), xmax},
		FarRight:  {ymax, back(xmax), ymin},
		NearRight: {xmin, xmax, back(ymin)},
		NearLeft:  {ymin, ymax, back(xmin)},
	}
	for f, edges := range walls {
		gl_ids.walls[f].buffer, gl_ids.walls[f].count = add(WallFacing(f), edges...)
	}

	if len(vs) > 0 {
		gl.GenBuffers(1, &gl_ids.vbuffer)
		gl.BindBuffer(gl.ARRAY_BUFFER, gl_ids.vbuffer)
		size := int(unsafe.Sizeof(roomVertex{}))
		gl.BufferData(gl.ARRAY_BUFFER, size*len(vs), unsafe.Pointer(&vs[0].x), gl.STATIC_DRAW)
	}
}
