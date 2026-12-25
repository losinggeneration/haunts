package house

import (
	"testing"

	"github.com/MobRulesGames/haunts/gui"
	"github.com/go-gl/mathgl/mgl32"
)

func TestBackWalls(t *testing.T) {
	tests := []struct {
		turn        int
		left, right WallFacing
	}{
		{0, FarLeft, FarRight},
		{1, FarRight, NearRight},
		{2, NearRight, NearLeft},
		{3, NearLeft, FarLeft},
		{4, FarLeft, FarRight},
	}
	for _, tt := range tests {
		left, right := backWalls(tt.turn)
		if left != tt.left || right != tt.right {
			t.Errorf("backWalls(%d) = %v, %v, want %v, %v", tt.turn, left, right, tt.left, tt.right)
		}
	}
}

func TestToView(t *testing.T) {
	// A 3 by 2 room at 10, 20.  Its back corner, the one between its two back
	// walls, has to end up at the high x and y corner of the turned rectangle.
	tests := []struct {
		turn         int
		backx, backy int
		want         [4]int
		name         string
	}{
		{0, 13, 22, [4]int{10, 20, 3, 2}, "no turn"},
		{1, 13, 20, [4]int{-22, 10, 2, 3}, "one turn"},
		{2, 10, 20, [4]int{-13, -22, 3, 2}, "two turns"},
		{3, 10, 22, [4]int{20, -13, 2, 3}, "three turns"},
	}
	for _, tt := range tests {
		x, y, dx, dy := toView(tt.turn, 10, 20, 3, 2)
		if got := [4]int{x, y, dx, dy}; got != tt.want {
			t.Errorf("%s: toView = %v, want %v", tt.name, got, tt.want)
		}
		bx, by := PointToView(tt.turn, float32(tt.backx), float32(tt.backy))
		if int(bx) != x+dx || int(by) != y+dy {
			t.Errorf("%s: back corner went to %v, %v, want %v, %v", tt.name, bx, by, x+dx, y+dy)
		}
	}
}

func TestMakeRoomMatsTurn(t *testing.T) {
	// Whatever the turn, the back corner of a room is the highest on screen.
	region := gui.Region{Dims: gui.Dims{Dx: 1024, Dy: 750}}
	vec4 := func(x, y float32) mgl32.Vec4 { return mgl32.Vec4{x, y, 0, 1} }
	room := &roomDef{Size: RoomSize{Dx: 4, Dy: 6}}
	back := [4][2]float32{{4, 6}, {4, 0}, {0, 0}, {0, 6}}
	for turn, b := range back {
		floor, _, _, _, _, _ := makeRoomMats(room, region, 2, 3, 65, 10, turn)
		top := floor.Mul4x1(vec4(b[0], b[1])).Y()
		for _, c := range roomCorners(4, 6) {
			if y := floor.Mul4x1(vec4(c[0], c[1])).Y(); y > top+0.001 {
				t.Errorf("turn %d: corner %v is above the back corner %v", turn, c, b)
			}
		}
	}
}

func TestMakeRoomMatsNoTurnIsUnchanged(t *testing.T) {
	// How the floor matrix was built before turns, tilted around the board's
	// diagonal before turning it 45 degrees.
	region := gui.Region{Point: gui.Point{X: 10, Y: 20}, Dims: gui.Dims{Dx: 800, Dy: 600}}
	fx, fy, angle, zoom := float32(3.5), float32(7), float32(62), float32(40)
	old := mgl32.Translate3D(float32(region.Dx/2+region.X), float32(region.Dy/2+region.Y), 0).
		Mul4(mgl32.HomogRotate3DZ(mgl32.DegToRad(45))).
		Mul4(mgl32.HomogRotate3D(-mgl32.DegToRad(angle), mgl32.Vec3{-1, 1, 0}.Normalize())).
		Mul4(mgl32.Scale3D(zoom, zoom, zoom)).
		Mul4(mgl32.Translate3D(-fx, -fy, 0))
	floor, _, _, _, _, _ := makeRoomMats(&roomDef{}, region, fx, fy, angle, zoom, 0)
	if !floor.ApproxEqualThreshold(old, 1e-3) {
		t.Errorf("makeRoomMats without a turn =\n%v\nwant\n%v", floor, old)
	}
}
