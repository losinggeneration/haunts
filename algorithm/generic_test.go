package algorithm

import (
	"slices"
	"strconv"
	"testing"
)

func TestChoose(t *testing.T) {
	even := func(n int) bool { return n%2 == 0 }
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{name: "empty", in: nil, want: nil},
		{name: "keeps order", in: []int{4, 1, 2, 3, 6}, want: []int{4, 2, 6}},
		{name: "drops all", in: []int{1, 3}, want: []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := slices.Clone(tt.in)
			Choose(&got, even)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Choose(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestMap(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		out  []string // initial contents of the output slice
		want []string
	}{
		{name: "empty", in: nil, out: nil, want: []string{}},
		{name: "fills", in: []int{1, 2}, out: nil, want: []string{"1", "2"}},
		{name: "overwrites longer output", in: []int{3}, out: []string{"a", "b"}, want: []string{"3"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := tt.out
			Map(tt.in, &out, strconv.Itoa)
			if !slices.Equal(out, tt.want) {
				t.Errorf("Map(%v) = %q, want %q", tt.in, out, tt.want)
			}
		})
	}
}
