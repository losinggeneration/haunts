package ai

import (
	"math/rand/v2"
	"testing"

	"github.com/MobRulesGames/haunts/game"
	"github.com/aarzilli/golua/lua"
)

func TestWanderParses(t *testing.T) {
	L := lua.NewState()
	defer L.Close()
	if L.LoadString(wander) != 0 {
		t.Fatal(L.ToString(-1))
	}
}

func TestRand(t *testing.T) {
	tests := []struct {
		name   string
		n      int
		lo, hi int // 0, 0 means nil
	}{
		{"empty list", 0, 0, 0},
		{"negative", -1, 0, 0},
		{"one", 1, 1, 1},
		{"several", 5, 1, 5},
	}
	a := &Ai{game: &game.Game{Rand: rand.NewPCG(1, 2)}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			L := lua.NewState()
			defer L.Close()
			for range 20 {
				L.PushInteger(int64(tt.n))
				randFunc(a)(L)
				switch {
				case tt.hi == 0 && !L.IsNil(-1):
					t.Fatalf("Rand(%d) = %v, want nil", tt.n, L.ToInteger(-1))
				case tt.hi > 0 && (L.ToInteger(-1) < tt.lo || L.ToInteger(-1) > tt.hi):
					t.Fatalf("Rand(%d) = %d, want %d to %d", tt.n, L.ToInteger(-1), tt.lo, tt.hi)
				}
				L.SetTop(0)
			}
		})
	}
}
