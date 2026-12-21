package algorithm

import (
	"slices"
	"testing"
)

// board is a grid graph: each cell costs its value to enter and 0 is a wall.
type board [][]int

func (b board) NumVertex() int { return len(b) * len(b[0]) }

func (b board) Adjacent(n int) ([]int, []float64) {
	w := len(b[0])
	x, y := n%w, n/w
	var adj []int
	var weight []float64
	try := func(nx, ny int) {
		if nx >= 0 && ny >= 0 && nx < w && ny < len(b) && b[ny][nx] > 0 {
			adj = append(adj, ny*w+nx)
			weight = append(weight, float64(b[ny][nx]))
		}
	}
	try(x-1, y)
	try(x, y-1)
	try(x+1, y)
	try(x, y+1)
	return adj, weight
}

// Vertices are numbered row by row:
//
//	0 1 2
//	3 4 5
//	6 7 8
var grid = board{
	{1, 9, 1},
	{1, 0, 1},
	{1, 1, 1},
}

func TestDijkstra(t *testing.T) {
	tests := []struct {
		name     string
		src, dst []int
		wantCost float64
		wantPath []int
	}{
		{name: "around the wall beats the expensive cell", src: []int{0}, dst: []int{2}, wantCost: 6, wantPath: []int{0, 3, 6, 7, 8, 5, 2}},
		{name: "source is destination", src: []int{4}, dst: []int{4}, wantCost: 0, wantPath: []int{4}},
		{name: "unreachable", src: []int{0}, dst: []int{4}, wantCost: -1, wantPath: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cost, path := Dijkstra(grid, tt.src, tt.dst)
			if cost != tt.wantCost || !slices.Equal(path, tt.wantPath) {
				t.Errorf("Dijkstra(%v, %v) = %v, %v, want %v, %v", tt.src, tt.dst, cost, path, tt.wantCost, tt.wantPath)
			}
		})
	}
}

func TestReachableDestinations(t *testing.T) {
	got := ReachableDestinations(grid, []int{0}, []int{8, 4, 2})
	if want := []int{2, 8}; !slices.Equal(got, want) {
		t.Errorf("ReachableDestinations = %v, want %v", got, want)
	}
}

func TestReachableWithinLimit(t *testing.T) {
	tests := []struct {
		name  string
		limit float64
		want  []int
	}{
		{name: "source only", limit: 0, want: []int{0}},
		{name: "limit is inclusive", limit: 2, want: []int{0, 3, 6}},
		{name: "expensive cell in reach", limit: 9, want: []int{0, 1, 2, 3, 5, 6, 7, 8}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ReachableWithinLimit(grid, []int{0}, tt.limit); !slices.Equal(got, tt.want) {
				t.Errorf("ReachableWithinLimit(%v) = %v, want %v", tt.limit, got, tt.want)
			}
		})
	}
}

type dag [][]int

func (d dag) NumVertex() int         { return len(d) }
func (d dag) Successors(v int) []int { return d[v] }

func TestTopoSort(t *testing.T) {
	tests := []struct {
		name string
		dag  dag
		want []int
	}{
		{name: "chain", dag: dag{{1}, {2}, {}}, want: []int{0, 1, 2}},
		{name: "successor listed first", dag: dag{{}, {0}}, want: []int{1, 0}},
		{name: "cycle", dag: dag{{1}, {0}}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TopoSort(tt.dag); !slices.Equal(got, tt.want) {
				t.Errorf("TopoSort(%v) = %v, want %v", tt.dag, got, tt.want)
			}
		})
	}
}
