package house

import (
	"testing"

	"github.com/MobRulesGames/haunts/gui"
	"github.com/go-gl/mathgl/mgl32"
)

func TestDragFocusFollowsTheMouse(t *testing.T) {
	// Whatever was under the mouse before a drag is under it afterwards, so
	// every point on the floor moves on screen exactly as far as the mouse.
	region := gui.Region{Point: gui.Point{X: 10, Y: 20}, Dims: gui.Dims{Dx: 1024, Dy: 750}}
	q := mgl32.Vec4{7, -3, 0, 1}
	tests := []struct {
		name       string
		zoom       float32
		turn       int
		mouseMoved mgl32.Vec2
	}{
		{"zoomed out", 17.7, 0, mgl32.Vec2{12, -5}},
		{"zoomed in", 70.6, 0, mgl32.Vec2{12, -5}},
		{"turned once", 40, 1, mgl32.Vec2{-3, 9}},
		{"turned twice", 40, 2, mgl32.Vec2{1, 1}},
		{"turned three times", 40, 3, mgl32.Vec2{-20, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			floor, ifloor := makeRoomMats(region, 5, 6, 62, tt.zoom, tt.turn)
			before := floor.Mul4x1(q).Vec2()
			// The game drags by the opposite of how far the mouse moved.
			f := dragFocus(floor, ifloor, region, 5, 6, float64(-tt.mouseMoved.X()), float64(-tt.mouseMoved.Y()))
			floor, _ = makeRoomMats(region, f.X(), f.Y(), 62, tt.zoom, tt.turn)
			moved := floor.Mul4x1(q).Vec2().Sub(before)
			if !moved.ApproxEqualThreshold(tt.mouseMoved, 1e-2) {
				t.Errorf("the floor moved %v on screen, want %v", moved, tt.mouseMoved)
			}
		})
	}
}

func TestWindowToBoardRoundTrip(t *testing.T) {
	// A point on the floor or a wall at the back goes to the screen and comes
	// back as the same point, whichever way the view is turned.
	const dx, dy = 8, 6
	points := map[WallFacing]mgl32.Vec2{
		onFloor:   {2, 3},
		FarLeft:   {5, dy + 2},
		FarRight:  {dx + 1.5, 4},
		NearRight: {3, -2.5},
		NearLeft:  {-1, 2},
	}
	for turn := range 4 {
		rv := &RoomViewer{room: &Room{roomDef: &roomDef{Size: RoomSize{Dx: dx, Dy: dy}}}, turn: turn, angle: 62, zoom: 40, fx: 4, fy: 3}
		rv.Render_region = gui.Region{Point: gui.Point{X: 10, Y: 20}, Dims: gui.Dims{Dx: 1024, Dy: 750}}
		rv.makeMat()
		left, right := backWalls(turn)
		for _, s := range []WallFacing{onFloor, left, right} {
			p := points[s]
			wx, wy := rv.BoardToWindowf(p.Elem())
			var got mgl32.Vec2
			got[0], got[1] = rv.WindowToBoardf(wx, wy)
			if !got.ApproxEqualThreshold(p, 1e-3) {
				t.Errorf("turn %d: %v on %d came back as %v", turn, p, s, got)
			}
		}
	}
}

func TestCenter(t *testing.T) {
	region := gui.Region{Point: gui.Point{X: 10, Y: 20}, Dims: gui.Dims{Dx: 724, Dy: 750}}
	mid := mgl32.Vec2{float32(region.X) + float32(region.Dx)/2, float32(region.Y) + float32(region.Dy)/2}
	tests := []struct {
		name string
		size RoomSize
		turn int
	}{
		{"tiny", RoomSize{"Tiny", 4, 4}, 0},
		{"long", RoomSize{"Medium_B", 15, 20}, 0},
		{"long, turned", RoomSize{"Medium_B", 15, 20}, 1},
		{"hall, turned twice", RoomSize{"Hall", 5, 19}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The viewer starts on an empty room, then a room is loaded into it.
			rv := RoomViewer{room: &Room{roomDef: &roomDef{}}, angle: 65, zoom: 12, turn: tt.turn}
			rv.Render_region = region
			rv.center()
			rv.room.Size = tt.size
			rv.center()
			m := rv.mat.Mul4x1(mgl32.Vec4{float32(tt.size.Dx) / 2, float32(tt.size.Dy) / 2, 0, 1}).Vec2()
			if !m.ApproxEqualThreshold(mid, 1e-2) {
				t.Errorf("the middle of the room is at %v, want %v", m, mid)
			}
		})
	}
}
