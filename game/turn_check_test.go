package game

import (
	"bytes"
	"encoding/gob"
	"strings"
	"testing"

	"github.com/MobRulesGames/haunts/base"
	"github.com/MobRulesGames/haunts/game/status"
)

func testEnt(id EntityId, name string, x, y float64, hp, ap int) *Entity {
	stats := status.MakeInst(status.Base{Hp_max: 5, Ap_max: 10, Corpus: 3})
	stats.SetHp(hp)
	stats.SetAp(ap)
	return &Entity{
		Defname:    name,
		entityDef:  &entityDef{ExplorerEnt: &ExplorerEnt{}},
		EntityInst: EntityInst{Id: id, X: x, Y: y, Stats: &stats},
	}
}

// fakeGame gobs like a Game does, without the sprites that a real one needs.
type fakeGame struct{ gameDataGobbable }

func (g fakeGame) GobEncode() ([]byte, error) {
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(g.gameDataGobbable)
	return buf.Bytes(), err
}

func TestPeekState(t *testing.T) {
	base.SetDatadir(t.TempDir()) // for the log
	state, err := base.ToGobToBase64(struct {
		Game  fakeGame
		Store []byte
	}{fakeGame{gameDataGobbable{Ents: []*Entity{testEnt(7, "Teen", 1, 2, 4, 9)}, Side: SideHaunt}}, []byte("store")})
	if err != nil {
		t.Fatal(err)
	}
	g, err := peekState(state)
	if err != nil {
		t.Fatal(err)
	}
	if g.Side != SideHaunt || len(g.Ents) != 1 || describe(g.Ents[0]) != describe(testEnt(7, "Teen", 1, 2, 4, 9)) {
		t.Errorf("peekState got side %v and %d entities: %+v", g.Side, len(g.Ents), g.Ents)
	}
	if _, err := peekState("not a state"); err == nil {
		t.Error("peekState of garbage worked")
	}
}

func TestCheckTurnEnd(t *testing.T) {
	replayed := []*Entity{testEnt(1, "Teen", 1, 1, 5, 0), testEnt(2, "Ghost", 2, 2, 0, 0)}
	for _, tc := range []struct {
		name   string
		theirs []*Entity
		want   []string // in the problems, in order
	}{
		{"the same", []*Entity{testEnt(1, "Teen", 1, 1, 5, 0)}, nil},
		{"the dead don't count", []*Entity{testEnt(1, "Teen", 1, 1, 5, 0), testEnt(2, "Ghost", 9, 9, 0, 0)}, nil},
		{"healed", []*Entity{testEnt(1, "Teen", 1, 1, 4, 0)}, []string{"5 Hp", "4 Hp"}},
		{"moved", []*Entity{testEnt(1, "Teen", 1, 3, 5, 0)}, []string{"at 1,1", "at 1,3"}},
		{"Ap doesn't count", []*Entity{testEnt(1, "Teen", 1, 1, 5, 3)}, nil},
		{"gone", nil, []string{"Teen is gone"}},
		{"extra", []*Entity{testEnt(1, "Teen", 1, 1, 5, 0), testEnt(3, "Ghost", 2, 2, 5, 0)}, []string{"Ghost 3 at 2,2", "only there for them"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			problems := checkTurnEnd(replayed, &gameDataGobbable{Ents: tc.theirs})
			got := strings.Join(problems, "\n")
			if (len(tc.want) == 0) != (len(problems) == 0) {
				t.Fatalf("problems:\n%s\nwant ones with %q", got, tc.want)
			}
			for _, want := range tc.want {
				i := strings.Index(got, want)
				if i < 0 {
					t.Fatalf("problems:\n%s\nwant ones with %q", got, tc.want)
				}
				got = got[i+len(want):]
			}
		})
	}
}

func TestCheckTurnStart(t *testing.T) {
	ours := []*Entity{testEnt(1, "Teen", 1, 1, 3, 0)}
	stronger := testEnt(1, "Teen", 1, 1, 3, 0)
	b := stronger.Stats.Base()
	b.Corpus++
	*stronger.Stats = status.MakeInst(b)
	stronger.Stats.SetHp(3)
	for _, tc := range []struct {
		name   string
		theirs []*Entity
		want   string
	}{
		{"new turn", []*Entity{testEnt(1, "Teen", 1, 1, 3, 10)}, ""},
		{"moved and hurt by the level", []*Entity{testEnt(1, "Teen", 8, 8, 1, 30)}, ""},
		{"removed", nil, ""},
		{"placed", []*Entity{testEnt(1, "Teen", 1, 1, 3, 10), testEnt(2, "Ghost", 4, 4, 5, 10)}, ""},
		{"healed", []*Entity{testEnt(1, "Teen", 1, 1, 5, 10)}, "Hp went up from 3 to 5"},
		{"swapped", []*Entity{testEnt(1, "Ghost", 1, 1, 3, 10)}, "Teen became Ghost"},
		{"stronger", []*Entity{stronger}, "stats changed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := strings.Join(checkTurnStart(ours, &gameDataGobbable{Ents: tc.theirs, Side: SideExplorers}), "\n")
			if (tc.want == "") != (got == "") || !strings.Contains(got, tc.want) {
				t.Errorf("problems:\n%s\nwant one with %q", got, tc.want)
			}
		})
	}
}

func TestNextActionRand(t *testing.T) {
	roll := func(g *Game) int {
		g.nextActionRand()
		return g.RandN(1 << 30)
	}
	var a, b Game
	a.net.key, b.net.key = "key", "key"
	a.net.seed, b.net.seed = 99, 99
	first := roll(&a)
	if got := roll(&b); got != first {
		t.Errorf("the same seed rolled %d and %d", first, got)
	}
	if got := roll(&a); got == first {
		t.Errorf("the next action rolled %d again", got)
	}

	var offline Game
	offline.Rand = b.Rand
	offline.nextActionRand()
	if offline.Rand != b.Rand {
		t.Error("an offline game got new dice")
	}
}
