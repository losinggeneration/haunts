package game

import (
	"testing"

	"github.com/MobRulesGames/haunts/base"
)

func TestExecForMissingEntity(t *testing.T) {
	base.SetDatadir(t.TempDir()) // for the log
	g := &Game{}
	g.current_exec = &BasicActionExec{Ent: 5}
	if g.setCurrentActionFromExec() {
		t.Error("setCurrentActionFromExec() = true, want false")
	}
	if g.current_exec != nil {
		t.Errorf("current_exec = %v, want nil", g.current_exec)
	}
}
