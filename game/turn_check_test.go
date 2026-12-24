package game

import (
	"bytes"
	"encoding/gob"
	"os"
	"path/filepath"
	"slices"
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
	dead := testEnt(5, "Teen", 2, 2, 0, 0)
	ours := []*Entity{testEnt(1, "Teen", 1, 1, 3, 0), dead}
	stronger := func(id EntityId, x, y float64) *Entity {
		ent := testEnt(id, "Teen", x, y, 3, 0)
		b := ent.Stats.Base()
		b.Corpus++
		*ent.Stats = status.MakeInst(b)
		ent.Stats.SetHp(3)
		return ent
	}
	teen := testEnt(1, "Teen", 1, 1, 3, 10)
	for _, tc := range []struct {
		name   string
		theirs []*Entity
		level  turnStartRule
		spawn  bool // whether the level spawns anything where the new ones are
		want   string
	}{
		{"new turn", []*Entity{teen}, turnStartRule{}, false, ""},
		{"hurt by the level", []*Entity{testEnt(1, "Teen", 1, 1, 1, 0)}, turnStartRule{}, false, ""},
		{"Ap from the level", []*Entity{testEnt(1, "Teen", 1, 1, 3, 30)}, turnStartRule{Ap: 30}, false, ""},
		{"killed", []*Entity{testEnt(1, "Teen", 1, 1, 0, 10)}, turnStartRule{}, false, ""},
		{"removed", nil, turnStartRule{}, false, "Teen is gone"},
		{"healed", []*Entity{testEnt(1, "Teen", 1, 1, 5, 10)}, turnStartRule{}, false, "Hp went up from 3 to 5"},
		{"swapped", []*Entity{testEnt(1, "Ghost", 1, 1, 3, 10)}, turnStartRule{}, false, "Teen became Ghost"},
		{"stronger", []*Entity{stronger(1, 1, 1)}, turnStartRule{}, false, "stats changed"},
		{"moved", []*Entity{testEnt(1, "Teen", 8, 1, 3, 10)}, turnStartRule{}, false, "moved from 1,1 to 8,1"},
		{"moved by the level", []*Entity{testEnt(1, "Teen", 8, 1, 3, 10)}, turnStartRule{Moves: true}, false, ""},
		{"extra Ap", []*Entity{testEnt(1, "Teen", 1, 1, 3, 12)}, turnStartRule{}, false, "has 12 Ap instead of 10"},
		{"came back", []*Entity{teen, testEnt(5, "Teen", 2, 2, 3, 10)}, turnStartRule{}, true, "Teen came back to life"},

		{"spawned", []*Entity{teen, testEnt(6, "Ghost", 4, 4, 5, 10)}, turnStartRule{}, true, ""},
		{"spawned tired", []*Entity{teen, testEnt(6, "Ghost", 4, 4, 5, 0)}, turnStartRule{}, true, ""},
		{"spawned dead", []*Entity{teen, testEnt(6, "Ghost", 4, 4, 0, 0)}, turnStartRule{}, false, ""},
		{"spawned elsewhere", []*Entity{teen, testEnt(6, "Ghost", 4, 4, 5, 10)}, turnStartRule{}, false, "isn't where the level spawns"},
		{"spawned on top", []*Entity{teen, testEnt(6, "Ghost", 1, 1, 5, 10)}, turnStartRule{}, true, "on top of something"},
		{"spawned with an old id", []*Entity{teen, testEnt(4, "Ghost", 4, 4, 5, 10)}, turnStartRule{}, true, "new with an old id"},
		{"spawned nothing", []*Entity{teen, testEnt(6, "Nothing", 4, 4, 5, 10)}, turnStartRule{}, true, "isn't anything"},
		{"spawned stronger", []*Entity{teen, stronger(6, 4, 4)}, turnStartRule{}, true, "has stats"},
		{"spawned with extra Ap", []*Entity{teen, testEnt(6, "Ghost", 4, 4, 5, 11)}, turnStartRule{}, true, "11 Ap, more than 5 and 10"},
		{"spawned with Ap from the level", []*Entity{teen, testEnt(6, "Ghost", 4, 4, 5, 12)}, turnStartRule{Ap: 12}, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			level := turnStartLevel{
				rule: func(*Entity) turnStartRule { return tc.level },
				def: func(name string) (status.Base, bool) {
					return status.Base{Hp_max: 5, Ap_max: 10, Corpus: 3}, name != "Nothing"
				},
				spawn: func(*Entity) (turnStartRule, bool) { return tc.level, tc.spawn },
				next:  6,
			}
			theirs := &gameDataGobbable{Ents: tc.theirs, Side: SideExplorers}
			got := strings.Join(checkTurnStart(ours, theirs, level), "\n")
			if (tc.want == "") != (got == "") || !strings.Contains(got, tc.want) {
				t.Errorf("problems:\n%s\nwant one with %q", got, tc.want)
			}
			// What it found is put back or taken out, apart from a swap or one
			// that's gone, which have nothing to put back.
			again := checkTurnStart(ours, theirs, level)
			if len(again) > 0 && !strings.Contains(tc.want, "became") && !strings.Contains(tc.want, "gone") {
				t.Errorf("after putting it back: %q", again)
			}
		})
	}
}

func TestPutBack(t *testing.T) {
	var g Game
	moved, swapped := testEnt(1, "Teen", 8, 1, 5, 12), testEnt(2, "Teen", 2, 2, 5, 10)
	gone, newer := testEnt(4, "Teen", 3, 3, 5, 10), testEnt(9, "Teen", 6, 6, 5, 10)
	object := &Entity{Defname: "Rift", EntityInst: EntityInst{Id: 10}}
	g.Ents = []*Entity{moved, swapped, gone, newer, object}
	fixed := map[EntityId]*Entity{
		1: testEnt(1, "Teen", 1, 1, 3, 10), 2: testEnt(2, "Ghost", 4, 4, 1, 1), 5: testEnt(5, "Teen", 7, 7, 5, 10),
	}
	g.putBack(fixed)
	for _, tc := range []struct {
		ent          *Entity
		x, y, hp, ap int
	}{
		{moved, 1, 1, 3, 10},
		{swapped, 2, 2, 5, 10}, // a different entity under that id
		{gone, 3, 3, 0, 10},    // gone there
		{newer, 6, 6, 0, 10},   // not there either
	} {
		x, y := tc.ent.Pos()
		if x != tc.x || y != tc.y || tc.ent.Stats.HpCur() != tc.hp || tc.ent.Stats.ApCur() != tc.ap {
			t.Errorf("entity %d is at %d,%d with %d Hp and %d Ap, want %d,%d with %d and %d",
				tc.ent.Id, x, y, tc.ent.Stats.HpCur(), tc.ent.Stats.ApCur(), tc.x, tc.y, tc.hp, tc.ap)
		}
	}
	if slices.Contains(g.Ents, object) || len(g.Ents) != 4 {
		t.Errorf("an object that isn't there is still in %v", g.Ents)
	}
	fixed[1].Stats.SetHp(1)
	if moved.Stats.HpCur() != 3 {
		t.Error("putBack shares its stats with the fix")
	}
}

// stubAction is only as much of an action as checkExec needs.
type stubAction struct {
	Action
	preppable bool
}

func (a stubAction) Preppable(*Entity, *Game) bool { return a.preppable }
func (a stubAction) String() string                { return "Fake" }

func TestCheckExec(t *testing.T) {
	var g Game
	g.net.side = SideHaunt
	ent := func(id EntityId, hp int, actions ...Action) *Entity {
		e := testEnt(id, "Teen", 1, 1, hp, 10)
		e.Actions = actions
		return e
	}
	ghost := ent(5, 5, stubAction{preppable: true})
	ghost.entityDef = &entityDef{HauntEnt: &HauntEnt{Level: LevelMinion}}
	g.Ents = []*Entity{
		ent(1, 5, stubAction{preppable: true}),
		ent(2, 0, stubAction{preppable: true}),
		ent(3, 5, stubAction{preppable: false}),
		ghost,
	}
	for _, tc := range []struct {
		name string
		exec BasicActionExec
		want string
	}{
		{"fine", BasicActionExec{Ent: 1}, ""},
		{"nobody", BasicActionExec{Ent: 9}, "entity 9, which isn't there"},
		{"no such action", BasicActionExec{Ent: 1, Index: 1}, "doesn't have action 1"},
		{"dead", BasicActionExec{Ent: 2}, "is dead"},
		{"can't now", BasicActionExec{Ent: 3}, "can't use Fake now"},
		{"ours", BasicActionExec{Ent: 5}, "isn't theirs"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := g.checkExec(&tc.exec)
			if (tc.want == "") != (got == "") || !strings.Contains(got, tc.want) {
				t.Errorf("got %q, want one with %q", got, tc.want)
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

func TestTurnStartRand(t *testing.T) {
	base.SetDatadir(t.TempDir()) // for the log
	start := func(turn int) int {
		var g Game
		g.net.key, g.net.seeds, g.Turn = "key", []uint64{7, 8}, turn
		g.turnStartRand()
		return g.RandN(1 << 30)
	}
	if a, b := start(2), start(2); a != b {
		t.Errorf("starting the same turn rolled %d and %d", a, b)
	}
	if a, b := start(1), start(2); a == b {
		t.Errorf("two turns both rolled %d", a)
	}
	var g Game
	g.net.key, g.net.seed, g.net.seeds, g.Turn = "key", 8, []uint64{7, 8}, 2
	g.turnStartRand()
	first := g.RandN(1 << 30)
	g.nextActionRand()
	if got := g.RandN(1 << 30); got == first {
		t.Errorf("the turn's first action rolled the same %d as its start", got)
	}

	for _, turn := range []int{0, 3} { // no seed for it
		g := Game{Turn: turn}
		g.net.key, g.net.seeds = "key", []uint64{7, 8}
		g.turnStartRand()
		if g.Rand != nil {
			t.Errorf("turn %d got dice without a seed", turn)
		}
	}
	var offline Game
	offline.net.seeds, offline.Turn = []uint64{7}, 1
	offline.turnStartRand()
	if offline.Rand != nil {
		t.Error("an offline game got new dice")
	}
}

func TestCheckStore(t *testing.T) {
	encode := func(code string) []byte {
		L := newTestState(t)
		if err := LuaDoString(L, code); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		L.GetGlobal("store")
		if err := LuaEncodeValue(&buf, L, -1); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	ours := encode(`store = {draws = 1, rift = {x = 2, y = 3}, told = true, [1] = "a", execs = {1}}`)
	tests := []struct {
		name   string
		theirs string
		want   []string
	}{
		{
			name: "built in another order",
			theirs: `store = {} store[1] = "a" store.execs = {2, 3} store.told = true
				store.rift = {} store.rift.y = 3 store.rift.x = 2 store.draws = 1`,
		},
		{
			name:   "different",
			theirs: `store = {draws = 3, rift = {x = 2, y = 4}, [1] = "a", extra = 1}`,
			want: []string{
				`store["draws"] is 1 here, 3 for them`,
				`store["extra"] is nil here, 1 for them`,
				`store["rift"] is {"x"=2, "y"=3} here, {"x"=2, "y"=4} for them`,
				`store["told"] is true here, nil for them`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkStore(ours, encode(tt.theirs), func(EntityId) bool { return true }, "execs")
			if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}
	if got := checkStore(ours, []byte("x"), nil); len(got) != 1 {
		t.Errorf("a broken store gave %v", got)
	}
}

func TestAnswers(t *testing.T) {
	L := newTestState(t)
	if err := LuaDoString(L, `__exec = {} execs = {__exec}`); err != nil {
		t.Fatal(err)
	}
	recordAnswer(L, "x.json", []string{"a"})
	recordAnswer(L, "y.json", nil)
	L.GetGlobal("execs")
	L.RawGeti(-1, 1)
	got := readAnswers(L, -1)
	L.Pop(2)
	if len(got) != 2 || strings.Join(got[0], " ") != "x.json a" || strings.Join(got[1], " ") != "y.json" {
		t.Errorf("read back %q", got)
	}

	// Without an action there's nowhere to keep them.
	L.PushNil()
	L.SetGlobal("__exec")
	recordAnswer(L, "x.json", []string{"b"})
	if top := L.GetTop(); top != 0 {
		t.Errorf("left %d values on the stack", top)
	}
}

func TestNextAnswer(t *testing.T) {
	dir := t.TempDir()
	base.SetDatadir(dir)
	if err := os.WriteFile(filepath.Join(dir, "choice.json"), []byte(`{"Pages": {"Start": {"Sections": [{"Id": "y"}, {"Id": "x"}]}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		answers  [][]string
		want     string
		problems int
	}{
		{name: "theirs", answers: [][]string{{"choice.json", "y"}}, want: "y"},
		{name: "after one we didn't see", answers: [][]string{{"other.json"}, {"choice.json", "y"}}, want: "y"},
		{name: "for another dialog", answers: [][]string{{"other.json", "y"}}, want: "x"},
		{name: "not an answer", answers: [][]string{{"choice.json", "z"}}, want: "x", problems: 1},
		{name: "none sent", want: "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var g Game
			g.net.answers = tt.answers
			got := g.nextAnswer("choice.json")
			if len(got) != 1 || got[0] != tt.want || len(g.net.problems) != tt.problems {
				t.Errorf("got %q with problems %q, want %s with %d", got, g.net.problems, tt.want, tt.problems)
			}
		})
	}
}
