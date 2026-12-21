package status_test

import (
	"bytes"
	"encoding/gob"
	"path/filepath"
	"testing"

	"github.com/MobRulesGames/haunts/base"
	"github.com/MobRulesGames/haunts/game/status"
)

var datadir string

func init() {
	datadir, _ = filepath.Abs("../../data_test")
	base.SetDatadir(datadir)
}

func TestConditions(t *testing.T) {
	status.RegisterAllConditions()

	t.Run("Conditions are loaded properly.", func(t *testing.T) {
		basic := status.MakeCondition("Basic Test")
		if _, ok := basic.(*status.BasicCondition); !ok {
			t.Errorf("MakeCondition(%q) type = %T, want *status.BasicCondition", "Basic Test", basic)
		}
		if got, want := basic.Strength(), 5; got != want {
			t.Errorf("Strength() = %d, want %d", got, want)
		}
		if got, want := basic.Kind(), status.Fire; got != want {
			t.Errorf("Kind() = %v, want %v", got, want)
		}
		var b status.Base
		b = basic.ModifyBase(b, status.Unspecified)
		if got, want := b.Attack, 3; got != want {
			t.Errorf("ModifyBase(...).Attack = %d, want %d", got, want)
		}
	})

	t.Run("Conditions can be gobbed without loss of type.", func(t *testing.T) {
		buf := bytes.NewBuffer(nil)
		enc := gob.NewEncoder(buf)

		var cs []status.Condition
		cs = append(cs, status.MakeCondition("Basic Test"))

		if err := enc.Encode(cs); err != nil {
			t.Fatalf("Encode() error = %v, want nil", err)
		}

		dec := gob.NewDecoder(buf)
		var cs2 []status.Condition
		if err := dec.Decode(&cs2); err != nil {
			t.Fatalf("Decode() error = %v, want nil", err)
		}

		if _, ok := cs2[0].(*status.BasicCondition); !ok {
			t.Errorf("decoded condition type = %T, want *status.BasicCondition", cs2[0])
		}
	})

	t.Run("Conditions stack properly", func(t *testing.T) {
		var s status.Inst
		fd := status.MakeCondition("Fire Debuff Attack")
		pd := status.MakeCondition("Poison Debuff Attack")
		pd2 := status.MakeCondition("Poison Debuff Attack 2")
		expectAttack := func(want int) {
			t.Helper()
			if got := s.AttackBonusWith(status.Unspecified); got != want {
				t.Errorf("AttackBonusWith(Unspecified) = %d, want %d", got, want)
			}
		}
		expectAttack(0)
		s.ApplyCondition(pd)
		expectAttack(-1)
		s.ApplyCondition(fd)
		expectAttack(-2)
		s.ApplyCondition(fd)
		expectAttack(-2)
		s.ApplyCondition(pd)
		expectAttack(-2)
		s.ApplyCondition(pd2)
		expectAttack(-3)
	})

	t.Run("Resistances work", func(t *testing.T) {
		var s status.Inst
		fr1 := status.MakeCondition("Fire Resistance")
		fr2 := status.MakeCondition("Greater Fire Resistance")
		expectCorpus := func(kind status.Kind, delta int) {
			t.Helper()
			got, want := s.CorpusVs(kind), s.CorpusVs("Unspecified")+delta
			if got != want {
				t.Errorf("CorpusVs(%q) = %d, want %d", kind, got, want)
			}
		}
		expectCorpus("Fire", 0)
		s.ApplyCondition(fr1)
		expectCorpus("Fire", 1)
		expectCorpus("Panic", 0)
		expectCorpus("Brutal", 0)
		s.ApplyCondition(fr2)
		expectCorpus("Fire", 3)
		expectCorpus("Panic", 0)
		expectCorpus("Brutal", 0)
	})

	t.Run("Basic conditions last the appropriate amount of time", func(t *testing.T) {
		var s status.Inst
		s.UnmarshalJSON([]byte(`
      {
        "Base": {
          "Hp_max": 100,
          "Ap_max": 10
        },
        "Dynamic": {
          "Hp": 100
        }
      }`))
		pd := status.MakeCondition("Poison Debuff Attack")
		pd2 := status.MakeCondition("Poison Debuff Attack 2")
		pd.Strength()
		pd2.Strength()
		expectHp := func(want int) {
			t.Helper()
			if got := s.HpCur(); got != want {
				t.Errorf("HpCur() = %d, want %d", got, want)
			}
		}
		expectHp(100)
		s.ApplyCondition(status.MakeCondition("Fire Debuff Attack"))
		expectHp(100)
		s.OnRound()
		expectHp(99)
		s.OnRound()
		expectHp(98)
		s.OnRound()
		expectHp(97)
		s.OnRound()
		expectHp(97)

		s.ApplyCondition(status.MakeCondition("Fire Debuff Attack"))
		s.OnRound()
		expectHp(96)
		s.ApplyCondition(status.MakeCondition("Fire Debuff Attack"))
		s.OnRound()
		expectHp(95)
		s.ApplyCondition(status.MakeCondition("Fire Debuff Attack"))
		s.OnRound()
		expectHp(94)
		s.OnRound()
		expectHp(93)
		s.OnRound()
		expectHp(92)
		s.OnRound()
		expectHp(92)

		s.ApplyCondition(status.MakeCondition("Fire Debuff Attack"))
		s.ApplyCondition(status.MakeCondition("Poison Debuff Attack"))
		s.OnRound()
		expectHp(90)
		s.ApplyCondition(status.MakeCondition("Fire Debuff Attack"))
		s.OnRound()
		expectHp(88)
		s.OnRound()
		expectHp(86)
		s.OnRound()
		expectHp(85)
		s.OnRound()
		expectHp(85)

		s.ApplyCondition(status.MakeCondition("Fire Debuff Attack"))
		s.ApplyCondition(status.MakeCondition("Poison Debuff Attack"))
		s.OnRound()
		expectHp(83)
		s.ApplyCondition(status.MakeCondition("Poison Debuff Attack 2"))
		s.OnRound()
		expectHp(80)
		s.ApplyCondition(status.MakeCondition("Poison Debuff Attack"))
		s.OnRound()
		expectHp(77)
		s.OnRound()
		expectHp(75)
		s.OnRound()
		expectHp(75)
	})
}
