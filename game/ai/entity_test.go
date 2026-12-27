package ai

import (
	"fmt"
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

// The stubs give Me one door, with cells (1,1) inside the room and (0,1)
// outside, and record what Wander asked for.
const wanderStubs = `
Calls = {}
local door = {}
Utils = {
  RoomContaining = function() return {} end,
  AllDoorsOn = function() return {door} end,
  DoorPositions = function() return {{X = 1, Y = 1}, {X = 0, Y = 1}} end,
  DoorIsOpen = function() return Open end,
  Rand = function(n) return n end,
  Exists = function() return true end,
}
Do = {
  DoorToggle = function() table.insert(Calls, "toggle"); Me.ApCur = Me.ApCur - 2 end,
  Move = function() table.insert(Calls, "move"); Me.ApCur = Me.ApCur - 1 end,
}
`

func TestWanderDoors(t *testing.T) {
	tests := []struct {
		name     string
		me       string
		open     bool
		want     string
		interact bool
	}{
		{"at a shut door opens it", "{X = 1, Y = 1}", false, "toggle", true},
		{"can't open doors", "{X = 1, Y = 1}", false, "move", false},
		{"at an open door walks through", "{X = 1, Y = 1}", true, "move", true},
		{"away from a shut door walks to it", "{X = 3, Y = 1}", false, "move", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			L := lua.NewState()
			defer L.Close()
			L.OpenLibs()
			actions := "{}"
			if tt.interact {
				actions = "{Interact = {}}"
			}
			setup := fmt.Sprintf("Open = %v\nMe = {Pos = %s, ApCur = 10, Actions = %s}\n", tt.open, tt.me, actions)
			if err := L.DoString(wanderStubs + setup + wander + "\nWent = Wander()"); err != nil {
				t.Fatal(err)
			}
			if err := L.DoString("First = Calls[1]"); err != nil {
				t.Fatal(err)
			}
			L.GetGlobal("First")
			if got := L.ToString(-1); got != tt.want {
				t.Errorf("first call = %q, want %q", got, tt.want)
			}
			L.GetGlobal("Went")
			if !L.ToBoolean(-1) {
				t.Error("Wander() = false, want true")
			}
		})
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
