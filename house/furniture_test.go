package house

import "testing"

func TestFurnitureMirrored(t *testing.T) {
	tests := []struct {
		flip bool
		turn int
		want bool
	}{
		{false, 0, false},
		{false, 1, true},
		{false, 2, false},
		{false, 3, true},
		{true, 0, true},
		{true, 1, false},
		{true, 2, true},
		{true, 3, false},
	}
	for _, tt := range tests {
		f := Furniture{Flip: tt.flip}
		if got := f.mirrored(tt.turn); got != tt.want {
			t.Errorf("Flip %t, turn %d: mirrored = %t, want %t", tt.flip, tt.turn, got, tt.want)
		}
	}
}
