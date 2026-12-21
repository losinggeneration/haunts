package actions_test

import (
	"bytes"
	"encoding/gob"
	"path/filepath"
	"testing"

	"github.com/MobRulesGames/haunts/base"
	"github.com/MobRulesGames/haunts/game"
	"github.com/MobRulesGames/haunts/game/actions"
)

var datadir string

func init() {
	datadir, _ = filepath.Abs("../../data_test")
	base.SetDatadir(datadir)
}

func TestActions(t *testing.T) {
	game.RegisterActions()

	t.Run("Actions are loaded properly.", func(t *testing.T) {
		basic := game.MakeAction("Basic Test")
		if _, ok := basic.(*actions.BasicAttack); !ok {
			t.Errorf("MakeAction(%q) type = %T, want *actions.BasicAttack", "Basic Test", basic)
		}
	})

	t.Run("Actions can be gobbed without loss of type.", func(t *testing.T) {
		buf := bytes.NewBuffer(nil)
		enc := gob.NewEncoder(buf)

		var as []game.Action
		as = append(as, game.MakeAction("Move Test"))
		as = append(as, game.MakeAction("Basic Test"))

		if err := enc.Encode(as); err != nil {
			t.Fatalf("Encode() error = %v, want nil", err)
		}

		dec := gob.NewDecoder(buf)
		var as2 []game.Action
		if err := dec.Decode(&as2); err != nil {
			t.Fatalf("Decode() error = %v, want nil", err)
		}

		if _, ok := as2[0].(*actions.Move); !ok {
			t.Errorf("decoded action[0] type = %T, want *actions.Move", as2[0])
		}
		if _, ok := as2[1].(*actions.BasicAttack); !ok {
			t.Errorf("decoded action[1] type = %T, want *actions.BasicAttack", as2[1])
		}
	})
}
