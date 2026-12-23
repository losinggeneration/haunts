package game

import (
	"bytes"
	"encoding/gob"
	"testing"

	"github.com/MobRulesGames/haunts/base"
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
