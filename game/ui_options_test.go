package game

import "testing"

func TestNextSize(t *testing.T) {
	sizes := [][2]int{{1024, 750}, {1280, 938}, {1536, 1125}}
	tests := []struct {
		name    string
		sizes   [][2]int
		current [2]int
		want    [2]int
	}{
		{"next", sizes, [2]int{1024, 750}, [2]int{1280, 938}},
		{"around", sizes, [2]int{1536, 1125}, [2]int{1024, 750}},
		{"not one of them", sizes, [2]int{800, 600}, [2]int{1024, 750}},
		{"only one", sizes[:1], [2]int{1024, 750}, [2]int{1024, 750}},
		{"none", nil, [2]int{800, 600}, [2]int{800, 600}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nextSize(tt.sizes, tt.current); got != tt.want {
				t.Errorf("nextSize(%v) = %v, want %v", tt.current, got, tt.want)
			}
		})
	}
}
