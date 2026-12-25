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
	room := &roomDef{}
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
			floor, ifloor, _, _, _, _ := makeRoomMats(room, region, 5, 6, 62, tt.zoom, tt.turn)
			before := floor.Mul4x1(q).Vec2()
			// The game drags by the opposite of how far the mouse moved.
			f := dragFocus(floor, ifloor, region, 5, 6, float64(-tt.mouseMoved.X()), float64(-tt.mouseMoved.Y()))
			floor, _, _, _, _, _ = makeRoomMats(room, region, f.X(), f.Y(), 62, tt.zoom, tt.turn)
			moved := floor.Mul4x1(q).Vec2().Sub(before)
			if !moved.ApproxEqualThreshold(tt.mouseMoved, 1e-2) {
				t.Errorf("the floor moved %v on screen, want %v", moved, tt.mouseMoved)
			}
		})
	}
}
