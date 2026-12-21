package game

import (
	"testing"

	"github.com/MobRulesGames/haunts/game/status"
)

type fakeAction struct {
	Action
}

func TestSetCurrentActionRefusesDeadEntity(t *testing.T) {
	stats := status.MakeInst(status.Base{Hp_max: 10})
	stats.SetHp(0)
	action := &fakeAction{}
	ent := &Entity{}
	ent.Stats = &stats
	ent.Actions = []Action{action}
	g := &Game{}
	g.selected_ent = ent

	if g.SetCurrentAction(action) {
		t.Error("SetCurrentAction() = true, want false")
	}
	if g.Action_state != noAction {
		t.Errorf("Action_state = %v, want %v", g.Action_state, noAction)
	}
}
