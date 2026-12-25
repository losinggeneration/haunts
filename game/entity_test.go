package game

import (
	"bytes"
	"encoding/gob"
	"testing"

	"github.com/MobRulesGames/haunts/base"
	"github.com/go-gl/mathgl/mgl32"
)

// Gear used to live in the entityDef that every entity of a kind shares, so
// giving one explorer gear gave it to all of them, and to every saved state.
func TestSetGearIsPerEntity(t *testing.T) {
	base.SetDatadir(t.TempDir()) // for the log
	base.RemoveRegistry("gear")
	base.RegisterRegistry("gear", map[string]*gearDef{"Antidote": {Name: "Antidote"}})
	def := &entityDef{ExplorerEnt: &ExplorerEnt{}}
	a := &Entity{entityDef: def}
	b := &Entity{entityDef: def}

	if !a.SetGear("Antidote") {
		t.Fatal("SetGear(Antidote) = false")
	}
	if b.Gear != nil {
		t.Errorf("other entity's Gear = %q, want nil", b.Gear.Name)
	}

	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(a.EntityInst); err != nil {
		t.Fatal(err)
	}
	var got EntityInst
	if err := gob.NewDecoder(&buf).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Gear == nil || got.Gear.Defname != "Antidote" {
		t.Errorf("Gear after gob = %+v, want Defname Antidote", got.Gear)
	}

	if !a.SetGear("") || a.Gear != nil {
		t.Errorf("Gear after removing = %v, want nil", a.Gear)
	}
}

// The art faces the screen, so walking the same way on the board needs a
// different facing once the view turns, or everyone walks backwards.
func TestViewFacing(t *testing.T) {
	tests := []struct {
		name string
		turn int
		dir  mgl32.Vec2
		want int
	}{
		{"along x, unturned", 0, mgl32.Vec2{1, 0}, 4},
		{"along x, a quarter turn", 1, mgl32.Vec2{1, 0}, 2},
		{"along x, half a turn", 2, mgl32.Vec2{1, 0}, 1},
		{"along x, three quarters", 3, mgl32.Vec2{1, 0}, 5},
		{"towards the viewer, unturned", 0, mgl32.Vec2{-1, -1}, 0},
		{"towards the viewer, half a turn", 2, mgl32.Vec2{-1, -1}, 3},
		{"a full turn is no turn", 4, mgl32.Vec2{-1, -1}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := viewFacing(tt.turn, tt.dir); got != tt.want {
				t.Errorf("viewFacing(%d, %v) = %d, want %d", tt.turn, tt.dir, got, tt.want)
			}
		})
	}
}

// boardDir undoes viewFacing, so turning the view all the way round leaves
// everyone facing the way they started.
func TestBoardDirRoundTrips(t *testing.T) {
	for turn := range 4 {
		for f := range facings {
			if got := viewFacing(turn, boardDir(turn, f)); got != f {
				t.Errorf("turn %d: viewFacing(boardDir(%d)) = %d", turn, f, got)
			}
			if got := viewFacing(4, boardDir(0, f)); got != f {
				t.Errorf("a full turn moved facing %d to %d", f, got)
			}
		}
	}
}
