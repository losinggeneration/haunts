package house

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestPolyClip(t *testing.T) {
	square := poly{{0, 0}, {0, 4}, {4, 4}, {4, 0}}
	tests := []struct {
		name  string
		edges []seg
		want  poly
	}{
		{name: "no edges", want: square},
		{name: "all inside", edges: []seg{{a: mgl32.Vec2{-1, 0}, b: mgl32.Vec2{-1, 1}}}, want: square},
		{name: "all outside", edges: []seg{{a: mgl32.Vec2{5, 0}, b: mgl32.Vec2{5, 1}}}, want: nil},
		{name: "touching from outside", edges: []seg{{a: mgl32.Vec2{4, 0}, b: mgl32.Vec2{4, 1}}}, want: nil},
		{name: "sharing an edge", edges: []seg{{a: mgl32.Vec2{0, 0}, b: mgl32.Vec2{0, 1}}}, want: square},
		{name: "cut in half", edges: []seg{{a: mgl32.Vec2{2, 0}, b: mgl32.Vec2{2, 1}}}, want: poly{{2, 0}, {2, 4}, {4, 4}, {4, 0}}},
		{
			name: "two edges",
			edges: []seg{
				{a: mgl32.Vec2{2, 0}, b: mgl32.Vec2{2, 1}},
				{a: mgl32.Vec2{0, 3}, b: mgl32.Vec2{1, 3}},
			},
			want: poly{{2, 0}, {2, 3}, {4, 3}, {4, 0}},
		},
		{name: "corner off", edges: []seg{{a: mgl32.Vec2{0, 2}, b: mgl32.Vec2{2, 4}}}, want: poly{{0, 0}, {0, 2}, {2, 4}, {4, 4}, {4, 0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := square.clip(tt.edges...)
			if !samePoly(got, tt.want) {
				t.Errorf("clip = %v, want %v", got, tt.want)
			}
		})
	}
}

// samePoly ignores which vertex comes first.
func samePoly(a, b poly) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	for shift := range a {
		same := true
		for i := range b {
			same = same && a[(i+shift)%len(a)].ApproxEqual(b[i])
		}
		if same {
			return true
		}
	}
	return false
}
