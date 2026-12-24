package game

import (
	"testing"

	"github.com/MobRulesGames/haunts/game/status"
)

type fakeAction struct {
	Action
}

type fakeExec struct {
	ActionExec
}

func TestPlayerExecOnlyInMainPhase(t *testing.T) {
	tests := []struct {
		state turnState
		want  bool
	}{
		{turnStateInit, false},
		{turnStateStart, false},
		{turnStateAiAction, true},
		{turnStateScriptOnAction, false},
		{turnStateMainPhaseOver, false},
		{turnStateEnd, false},
	}
	for _, tt := range tests {
		g := &Game{}
		g.Turn_state = tt.state
		g.playerExec(&fakeExec{})
		if got := g.current_exec != nil; got != tt.want {
			t.Errorf("state %v: started = %t, want %t", tt.state, got, tt.want)
		}
	}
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
