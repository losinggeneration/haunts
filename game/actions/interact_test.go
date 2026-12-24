package actions_test

import (
	"testing"

	"github.com/MobRulesGames/haunts/game"
	"github.com/MobRulesGames/haunts/game/actions"
	"github.com/MobRulesGames/haunts/game/status"
	"github.com/MobRulesGames/haunts/house"
)

// Toggling a door for real needs a whole house, so only the refusals are
// here.
func TestAiToggleDoorRefuses(t *testing.T) {
	tests := []struct {
		name string
		ap   int
	}{
		{name: "no ap left", ap: 0},
		{name: "spent more than it had", ap: -3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stats := status.MakeInst(status.Base{Ap_max: 10, Hp_max: 10})
			stats.SetAp(tt.ap)
			ent := &game.Entity{}
			ent.Stats = &stats
			a := actions.Interact{InteractDef: &actions.InteractDef{Ap: 1}}
			if exec := a.AiToggleDoor(ent, &house.Door{}); exec != nil {
				t.Errorf("AiToggleDoor() = %v, want nil", exec)
			}
		})
	}
}
