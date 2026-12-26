package house

import (
	"math"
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
	back := [4][2]float32{{4, 6}, {4, 0}, {0, 0}, {0, 6}}
	for turn, b := range back {
		floor, _ := makeRoomMats(region, 2, 3, 65, 10, turn)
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
	floor, _ := makeRoomMats(region, fx, fy, angle, zoom, 0)
	if !floor.ApproxEqualThreshold(old, 1e-3) {
		t.Errorf("makeRoomMats without a turn =\n%v\nwant\n%v", floor, old)
	}
}

func TestWallU(t *testing.T) {
	const dx, dy = 4, 6
	frac := func(u float32) float32 { return u - float32(math.Floor(float64(u))) }
	near := func(a, b float32) bool { return math.Abs(float64(frac(a)-frac(b))) < 1e-5 }

	// Without a turn it's what it always was: 0 on the left, the back corner
	// as far along as the left wall is long, 1 on the right.
	if ul, ub, ur := wallU(dx, dy, 0); ul != 0 || ub != 0.4 || ur != 1 {
		t.Errorf("wallU(turn 0) = %v, %v, %v, want 0, 0.4, 1", ul, ub, ur)
	}

	// Each wall gets the same stretch of the texture whenever it's drawn.
	type stretch struct{ from, to float32 }
	seen := make(map[WallFacing]stretch)
	for turn := range 4 {
		ul, ub, ur := wallU(dx, dy, turn)
		left, right := backWalls(turn)
		for _, w := range []struct {
			facing WallFacing
			s      stretch
		}{{left, stretch{ul, ub}}, {right, stretch{ub, ur}}} {
			if w.s.to-w.s.from <= 0 {
				t.Errorf("turn %d: wall %d runs backwards, %v", turn, w.facing, w.s)
			}
			if old, ok := seen[w.facing]; ok && (!near(old.from, w.s.from) || !near(old.to, w.s.to)) {
				t.Errorf("turn %d: wall %d shows %v, it showed %v before", turn, w.facing, w.s, old)
			}
			seen[w.facing] = w.s
		}
	}
	if len(seen) != 4 {
		t.Errorf("only walls %v were drawn", seen)
	}
}

func TestFold(t *testing.T) {
	const dx, dy = 8, 6
	tests := []struct {
		p    mgl32.Vec2
		on   WallFacing
		want mgl32.Vec3
	}{
		{mgl32.Vec2{2, 3}, onFloor, mgl32.Vec3{2, 3, 0}},
		{mgl32.Vec2{5, dy + 2}, FarLeft, mgl32.Vec3{5, dy, -2}},
		{mgl32.Vec2{dx + 1.5, 4}, FarRight, mgl32.Vec3{dx, 4, -1.5}},
		{mgl32.Vec2{3, -2.5}, NearRight, mgl32.Vec3{3, 0, -2.5}},
		{mgl32.Vec2{-1, 2}, NearLeft, mgl32.Vec3{0, 2, -1}},
	}
	for _, tt := range tests {
		on := surfaceOf(tt.p.X(), tt.p.Y(), dx, dy)
		got := fold(tt.p.X(), tt.p.Y(), dx, dy)
		if on != tt.on || got != tt.want {
			t.Errorf("fold(%v) = %v on %d, want %v on %d", tt.p, got, on, tt.want, tt.on)
		}
		if back := unfold(on, got, dx, dy); back != tt.p {
			t.Errorf("unfold(fold(%v)) = %v", tt.p, back)
		}
	}
}

func TestUprightOn(t *testing.T) {
	// A wall texture's up goes up its wall, and its right goes right across
	// the screen when the wall is at the back.
	const dx, dy = 8, 6
	region := gui.Region{Dims: gui.Dims{Dx: 1024, Dy: 750}}
	centers := map[WallFacing]mgl32.Vec2{
		FarLeft:   {4, dy + 2},
		FarRight:  {dx + 2, 3},
		NearRight: {4, -2},
		NearLeft:  {-2, 3},
	}
	for turn := range 4 {
		floor, _ := makeRoomMats(region, 4, 3, 62, 40, turn)
		left, right := backWalls(turn)
		for _, s := range []WallFacing{left, right} {
			c := centers[s]
			turned := mgl32.Rotate2D(uprightOn(s))
			at := func(d mgl32.Vec2) mgl32.Vec3 {
				p := c.Add(turned.Mul2x1(d).Mul(0.1))
				return fold(p.X(), p.Y(), dx, dy)
			}
			mid := fold(c.X(), c.Y(), dx, dy)
			if up := at(mgl32.Vec2{0, 1}).Sub(mid); up.Z() >= 0 || up.Vec2().Len() > 1e-5 {
				t.Errorf("turn %d, wall %d: up goes %v", turn, s, up)
			}
			screen := func(p mgl32.Vec3) float32 { return floor.Mul4x1(p.Vec4(1)).X() }
			if screen(at(mgl32.Vec2{1, 0})) <= screen(mid) {
				t.Errorf("turn %d, wall %d: right goes left on screen", turn, s)
			}
		}
	}
}
