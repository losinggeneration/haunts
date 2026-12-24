package game

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"io"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/MobRulesGames/haunts/base"
	"github.com/MobRulesGames/haunts/game/status"
	"github.com/aarzilli/golua/lua"
)

// Online the other player sends the state that their turn started in, what
// they did, and the state that it ended in. Their copy of the game could have
// been changed to send anything, so what they send gets checked against what we
// know.

// gameBytes keeps a gobbed Game as it is, so that a state can be looked at
// without loading it.
type gameBytes []byte

func (b *gameBytes) GobDecode(data []byte) error {
	*b = bytes.Clone(data)
	return nil
}

// peekState decodes the part of a state from SaveGameState that has the
// entities, without loading it into the game.
func peekState(state string) (*gameDataGobbable, error) {
	ts, err := splitState(state)
	if err != nil {
		return nil, err
	}
	var g gameDataGobbable
	if err := gob.NewDecoder(bytes.NewReader(ts.Game)).Decode(&g); err != nil {
		return nil, err
	}
	return &g, nil
}

type splitTotalState struct {
	Game  gameBytes
	Store []byte
}

func splitState(state string) (ts splitTotalState, err error) {
	err = base.FromBase64FromGob(&ts, state)
	return ts, err
}

// checkStore compares the level's store from our replay of the other player's
// turn with the one they sent, both as LuaEncodeValue wrote them. Keys in skip
// aren't compared. Entities that aren't there anymore are nil, like they are
// once a state is loaded.
func checkStore(ours, theirs []byte, exists func(EntityId) bool, skip ...string) []string {
	a, err := storeTable(ours, exists)
	if err != nil {
		return []string{fmt.Sprintf("can't read our store: %v", err)}
	}
	b, err := storeTable(theirs, exists)
	if err != nil {
		return []string{fmt.Sprintf("can't read their store: %v", err)}
	}
	for _, k := range skip {
		k = strconv.Quote(k)
		delete(a, k)
		delete(b, k)
	}
	var problems []string
	for k, v := range a {
		if b[k] != v {
			problems = append(problems, fmt.Sprintf("store[%s] is %s here, %s for them", k, v, cmp.Or(b[k], "nil")))
		}
	}
	for k, v := range b {
		if _, ok := a[k]; !ok {
			problems = append(problems, fmt.Sprintf("store[%s] is nil here, %s for them", k, v))
		}
	}
	slices.Sort(problems)
	return problems
}

// storeTable reads a store as its keys and values, each written the same way
// for the same value, whatever order Lua kept its tables in.
func storeTable(store []byte, exists func(EntityId) bool) (map[string]string, error) {
	r := storeReader{bytes.NewReader(store), exists}
	var le luaEncodable
	if err := binary.Read(r, binary.LittleEndian, &le); err != nil {
		return nil, err
	}
	if le != luaEncTable {
		return nil, fmt.Errorf("not a table: %d", le)
	}
	return r.table()
}

type storeReader struct {
	*bytes.Reader
	exists func(EntityId) bool
}

func (r storeReader) table() (map[string]string, error) {
	m := make(map[string]string)
	for {
		cont, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		if cont == 0 {
			return m, nil
		}
		k, err := r.value()
		if err != nil {
			return nil, err
		}
		v, err := r.value()
		if err != nil {
			return nil, err
		}
		if k != "nil" && v != "nil" {
			m[k] = v
		}
	}
}

// value mirrors LuaDecodeValue.
func (r storeReader) value() (string, error) {
	var le luaEncodable
	if err := binary.Read(r, binary.LittleEndian, &le); err != nil {
		return "", err
	}
	switch le {
	case luaEncBool:
		b, err := r.ReadByte()
		return strconv.FormatBool(b == 1), err
	case luaEncNumber:
		var f float64
		err := binary.Read(r, binary.LittleEndian, &f)
		return strconv.FormatFloat(f, 'g', -1, 64), err
	case luaEncNil:
		return "nil", nil
	case luaEncEntity:
		var id uint64
		err := binary.Read(r, binary.LittleEndian, &id)
		if !r.exists(EntityId(id)) {
			return "nil", err
		}
		return fmt.Sprintf("entity %d", id), err
	case luaEncString:
		var n uint32
		if err := binary.Read(r, binary.LittleEndian, &n); err != nil {
			return "", err
		}
		b := make([]byte, n)
		_, err := io.ReadFull(r, b)
		return strconv.Quote(string(b)), err
	case luaEncTable:
		m, err := r.table()
		if err != nil {
			return "", err
		}
		var kv []string
		for k, v := range m {
			kv = append(kv, k+"="+v)
		}
		slices.Sort(kv)
		return "{" + strings.Join(kv, ", ") + "}", nil
	}
	return "", fmt.Errorf("unknown lua value id %d", le)
}

// living returns the entities that aren't dead, by id.
func living(ents []*Entity) map[EntityId]*Entity {
	m := make(map[EntityId]*Entity)
	for _, ent := range ents {
		if !ent.Dead() {
			m[ent.Id] = ent
		}
	}
	return m
}

// turnStartRule is what a level does to an entity when its side's turn starts,
// beyond what always happens: the most Ap it gives it, if that's more than
// usual, and whether it can move it.
type turnStartRule struct {
	Ap    int
	Moves bool
}

// checkTurnStart compares the state that the other player's turn started in
// with ours from the end of the turn before it. In between their side's
// conditions ran and their level script started the turn, which can place new
// entities and take away Ap, so only what doesn't change then is checked: what
// everything is and where, its stats and conditions, that nobody got healed,
// and that their side has no more Ap than its conditions give it. Some levels
// do more, level says what for an entity.
//
// What doesn't check out gets put back in theirs, so that their turn can be
// replayed from where it should have started.
func checkTurnStart(ours []*Entity, theirs *gameDataGobbable, level func(*Entity) turnStartRule) []string {
	var problems []string
	now := living(theirs.Ents)
	for id, ent := range living(ours) {
		other := now[id]
		if other == nil {
			continue // it could have been killed by a condition, or removed
		}
		if other.Defname != ent.Defname {
			problems = append(problems, fmt.Sprintf("%s became %s", ent.Defname, other.Defname))
			continue
		}
		rule := level(ent)
		x, y := ent.Pos()
		if ox, oy := other.Pos(); (ox != x || oy != y) && !rule.Moves {
			problems = append(problems, fmt.Sprintf("%s moved from %d,%d to %d,%d", ent.Defname, x, y, ox, oy))
			other.X, other.Y = ent.X, ent.Y
		}
		if ent.Stats == nil || other.Stats == nil {
			continue
		}
		next := copyStats(ent.Stats)
		if ent.Side() == theirs.Side {
			next.OnRound()
		}
		if ent.Stats.Base() != other.Stats.Base() {
			problems = append(problems, fmt.Sprintf("%s's stats changed from %+v to %+v", ent.Defname, ent.Stats.Base(), other.Stats.Base()))
			*other.Stats = copyStats(&next)
		}
		if ent.Side() == theirs.Side {
			if ap := max(next.ApCur(), rule.Ap); other.Stats.ApCur() > ap {
				problems = append(problems, fmt.Sprintf("%s has %d Ap instead of %d", ent.Defname, other.Stats.ApCur(), ap))
				other.Stats.SetAp(ap)
			}
		}
		if other.Stats.HpCur() > next.HpCur() {
			problems = append(problems, fmt.Sprintf("%s's Hp went up from %d to %d", ent.Defname, next.HpCur(), other.Stats.HpCur()))
			other.Stats.SetHp(next.HpCur())
		}
		had := next.ConditionNames()
		for _, name := range other.Stats.ConditionNames() {
			if !slices.Contains(had, name) {
				problems = append(problems, fmt.Sprintf("%s got %s", ent.Defname, name))
				other.Stats.RemoveCondition(name)
			}
		}
	}
	slices.Sort(problems)
	return problems
}

// copyStats returns a copy of s that shares nothing with it.
func copyStats(s *status.Inst) status.Inst {
	var c status.Inst
	data, err := s.GobEncode()
	if err == nil {
		err = c.GobDecode(data)
	}
	if err != nil {
		base.Error().Printf("Unable to copy stats: %v", err)
		return *s
	}
	return c
}

// checkTurnEnd compares our replay of the other player's turn with the state
// that they say it ended in.
func checkTurnEnd(replayed []*Entity, theirs *gameDataGobbable) []string {
	var problems []string
	ours, other := living(replayed), living(theirs.Ents)
	for id, ent := range ours {
		if other[id] == nil {
			problems = append(problems, fmt.Sprintf("%s is gone for them", ent.Defname))
		} else if a, b := describe(ent), describe(other[id]); a != b {
			problems = append(problems, fmt.Sprintf("%s here, %s for them", a, b))
		}
	}
	for id, ent := range other {
		if ours[id] == nil {
			problems = append(problems, fmt.Sprintf("%s is only there for them", describe(ent)))
		}
	}
	slices.Sort(problems) // the maps are in any order
	return problems
}

// describe says everything about an entity that a turn changes, and that
// matters later. Ap doesn't, every side gets theirs back when their turn starts,
// and levels take away what's left at the end of one.
func describe(ent *Entity) string {
	x, y := ent.Pos()
	s := fmt.Sprintf("%s %d at %d,%d", ent.Defname, ent.Id, x, y)
	if ent.Stats != nil {
		conditions := ent.Stats.ConditionNames()
		slices.Sort(conditions)
		s += fmt.Sprintf(" with %d Hp, conditions %v", ent.Stats.HpCur(), conditions)
	}
	if ent.Gear != nil {
		s += ", gear " + ent.Gear.Defname
	}
	return s
}

// execEnts returns a game to decode the execs of the other player's turn with.
// They can be for entities that we don't have yet: ones placed when the turn
// started, or spawned during it. Lua only keeps their ids, and looks them up
// in g when it uses them, which is after the replay loaded the turn.
func execEnts(g *Game, before *gameDataGobbable, after string) *Game {
	lookup := &Game{}
	lookup.Ents = before.Ents
	if end, err := peekState(after); err == nil {
		lookup.Ents = append(lookup.Ents, end.Ents...)
	}
	for _, ent := range lookup.Ents {
		base.GetObject("entities", ent) // for its Name
		ent.game = g
	}
	return lookup
}

// nextActionRand gives the next action its own random numbers. Online they come
// from the seed that the server picked for the turn, so a player can't choose
// how their dice land, and the other player's replay rolls the same ones.
func (g *Game) nextActionRand() {
	if g.net.key == "" {
		return
	}
	g.Rand = rand.NewPCG(g.net.seed, g.net.actions)
	g.net.actions++
}

// checkExec says why the other player couldn't have done exec, or returns ""
// if they could. The action itself checks the rest when it runs, like whether
// a move's path is there and what it costs.
func (g *Game) checkExec(exec ActionExec) string {
	ent := g.EntityById(exec.EntityId())
	if ent == nil {
		return fmt.Sprintf("an action for entity %d, which isn't there", exec.EntityId())
	}
	index := exec.ActionIndex()
	switch {
	case index < 0 || index >= len(ent.Actions):
		return fmt.Sprintf("%s %d doesn't have action %d", ent.Defname, ent.Id, index)
	case ent.Side() == g.net.side || (ent.Side() != SideHaunt && ent.Side() != SideExplorers):
		return fmt.Sprintf("%s %d isn't theirs", ent.Defname, ent.Id)
	case ent.Dead():
		return fmt.Sprintf("%s %d is dead", ent.Defname, ent.Id)
	case !ent.Actions[index].Preppable(ent, g):
		return fmt.Sprintf("%s %d can't use %s now", ent.Defname, ent.Id, ent.Actions[index].String())
	}
	return ""
}

// putBack gives the entities where they are and what they have in fixed.  One
// that isn't in fixed, and isn't newer than everything that is, was gone there
// so it goes here too.
func (g *Game) putBack(fixed map[EntityId]*Entity) {
	var newest EntityId
	for id := range fixed {
		newest = max(newest, id)
	}
	for _, ent := range g.Ents {
		fix := fixed[ent.Id]
		if fix == nil && ent.Id <= newest && ent.Stats != nil {
			ent.Stats.SetHp(0)
		}
		if fix == nil || fix.Defname != ent.Defname {
			continue
		}
		ent.X, ent.Y = fix.X, fix.Y
		if ent.Stats != nil && fix.Stats != nil {
			*ent.Stats = copyStats(fix.Stats)
		}
		// Otherwise one that died for them, but not here, would still be dead.
		if ent.Sprite() != nil && fix.Sprite() != nil {
			if err := ent.Sprite().SetSpriteState(fix.Sprite().GetSpriteState()); err != nil {
				base.Error().Printf("Unable to put back %s's sprite: %v", ent.Defname, err)
			}
		}
	}
}

// replaying says whether the level is replaying the other player's turn, which
// every level says in its global replaying.
func replaying(L *lua.State) bool {
	L.GetGlobal("replaying")
	defer L.Pop(1)
	return L.ToBoolean(-1)
}

// recordAnswer keeps how the dialog at path was answered with the action that
// the level is running OnAction for, if it is, so that the other player's
// replay gets the same answer. The level keeps that exec in the execs that it
// sends.
func recordAnswer(L *lua.State, path string, answer []string) {
	L.GetGlobal("__exec")
	defer L.Pop(1)
	if !L.IsTable(-1) {
		return
	}
	L.GetField(-1, "__answers")
	if !L.IsTable(-1) {
		L.Pop(1)
		L.NewTable()
		L.PushValue(-1)
		L.SetField(-3, "__answers")
	}
	pushStrings(L, append([]string{path}, answer...))
	L.RawSeti(-2, int(L.ObjLen(-2))+1)
	L.Pop(1)
}

// readAnswers returns the answers that recordAnswer kept with the exec at index.
func readAnswers(L *lua.State, index int) [][]string {
	L.GetField(index, "__answers")
	defer L.Pop(1)
	if !L.IsTable(-1) {
		return nil
	}
	var answers [][]string
	for i := 1; i <= int(L.ObjLen(-1)); i++ {
		L.RawGeti(-1, i)
		var answer []string
		if L.IsTable(-1) {
			for j := 1; j <= int(L.ObjLen(-1)); j++ {
				L.RawGeti(-1, j)
				answer = append(answer, L.ToString(-1))
				L.Pop(1)
			}
		}
		answers = append(answers, answer)
		L.Pop(1)
	}
	return answers
}

func pushStrings(L *lua.State, s []string) {
	L.NewTable()
	for i, v := range s {
		L.PushString(v)
		L.RawSeti(-2, i+1)
	}
}

// nextAnswer is how the other player answered the dialog at path, the next time
// that it came up in the action that's being replayed. The replay can show
// dialogs that they didn't see, those are skipped. If it isn't one of the
// dialog's answers, or they didn't say, it's the first one.
func (g *Game) nextAnswer(path string) []string {
	var answer []string
	for i, a := range g.net.answers {
		if len(a) > 0 && a[0] == path {
			answer, g.net.answers = a[1:], g.net.answers[i+1:]
			break
		}
	}
	choices := dialogChoices(path)
	for _, a := range answer {
		if !slices.Contains(choices, a) {
			g.net.problems = append(g.net.problems, fmt.Sprintf("they answered %s with %q", path, a))
			answer = nil
			break
		}
	}
	if answer == nil && len(choices) > 0 {
		answer = choices[:1]
	}
	return answer
}
