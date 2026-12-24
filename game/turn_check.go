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

// turnStartLevel is what checkTurnStart needs to know about the level, and the
// game, to tell what could have happened when the other player's turn started.
type turnStartLevel struct {
	// What the level does to an entity that was there already.
	rule func(*Entity) turnStartRule

	// What a new entity has to be: the stats its definition gives it, if
	// there is one, and whether the level can spawn it where it is, and what
	// it does to it then.
	def   func(defname string) (status.Base, bool)
	spawn func(*Entity) (turnStartRule, bool)

	// The id that the next new entity gets.
	next EntityId
}

// checkTurnStart compares the state that the other player's turn started in
// with ours from the end of the turn before it. In between their side's
// conditions ran and their level script started the turn, which can place new
// entities, take away Ap and Hp, and remove them, so only what doesn't change
// then is checked: what everything is and where, its stats and conditions,
// that nobody got healed or more Ap than their conditions give them, and
// that whoever is gone died. Some levels do more, level says what.
//
// New entities have to be what their definition makes, each in a cell of its
// own, where the level can spawn them. How many of them there are, and where
// exactly the dice put them, isn't checked.
//
// What doesn't check out gets put back in theirs, and what shouldn't be there
// is taken out, so that their turn can be replayed from where it should have
// started.
func checkTurnStart(ours []*Entity, theirs *gameDataGobbable, level turnStartLevel) []string {
	var problems []string
	now := living(theirs.Ents)
	there := make(map[EntityId]bool)
	for _, ent := range theirs.Ents {
		there[ent.Id] = true
	}
	for id, ent := range living(ours) {
		other := now[id]
		next := status.Inst{}
		if ent.Stats != nil {
			next = copyStats(ent.Stats)
			if ent.Side() == theirs.Side {
				next.OnRound()
			}
		}
		if other == nil {
			if !there[id] && ent.Stats != nil && next.HpCur() > 0 {
				problems = append(problems, fmt.Sprintf("%s is gone", ent.Defname))
			}
			continue // otherwise it was killed, or it was an object
		}
		if other.Defname != ent.Defname {
			problems = append(problems, fmt.Sprintf("%s became %s", ent.Defname, other.Defname))
			continue
		}
		rule := level.rule(ent)
		x, y := ent.Pos()
		if ox, oy := other.Pos(); (ox != x || oy != y) && !rule.Moves {
			problems = append(problems, fmt.Sprintf("%s moved from %d,%d to %d,%d", ent.Defname, x, y, ox, oy))
			other.X, other.Y = ent.X, ent.Y
		}
		if ent.Stats == nil || other.Stats == nil {
			continue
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
		had, has := next.ConditionNames(), other.Stats.ConditionNames()
		for _, name := range has {
			if !slices.Contains(had, name) {
				problems = append(problems, fmt.Sprintf("%s got %s", ent.Defname, name))
				other.Stats.RemoveCondition(name)
			}
		}
		for _, name := range had {
			if !slices.Contains(has, name) {
				problems = append(problems, fmt.Sprintf("%s lost %s", ent.Defname, name))
				hp, ap := other.Stats.HpCur(), other.Stats.ApCur()
				*other.Stats = copyStats(&next)
				other.Stats.SetHp(hp)
				other.Stats.SetAp(ap)
			}
		}
	}

	known := make(map[EntityId]bool)
	for _, ent := range ours {
		known[ent.Id] = true
	}
	taken := make(map[[2]int]int)
	for _, ent := range now {
		x, y := ent.Pos()
		taken[[2]int{x, y}]++
	}
	alive := living(ours)
	var kept []*Entity
	for _, ent := range theirs.Ents {
		switch {
		case ent.Dead():
		case !known[ent.Id]:
			if problem := level.checkNew(ent, taken); problem != "" {
				problems = append(problems, problem)
				continue
			}
		case alive[ent.Id] == nil && ent.Stats != nil:
			problems = append(problems, fmt.Sprintf("%s came back to life", ent.Defname))
			continue
		}
		kept = append(kept, ent)
	}
	theirs.Ents = kept
	slices.Sort(problems)
	return problems
}

// checkNew says why ent couldn't have been spawned when the turn started, or
// returns "" if it could. taken counts the entities in each cell.
func (level turnStartLevel) checkNew(ent *Entity, taken map[[2]int]int) string {
	x, y := ent.Pos()
	if ent.Id < level.next {
		return fmt.Sprintf("%s %d at %d,%d is new with an old id", ent.Defname, ent.Id, x, y)
	}
	def, ok := level.def(ent.Defname)
	if !ok {
		return fmt.Sprintf("%s at %d,%d isn't anything that can be spawned", ent.Defname, x, y)
	}
	if ent.Stats != nil && ent.Stats.Base() != def {
		return fmt.Sprintf("new %s at %d,%d has stats %+v instead of %+v", ent.Defname, x, y, ent.Stats.Base(), def)
	}
	if taken[[2]int{x, y}] > 1 {
		return fmt.Sprintf("new %s at %d,%d is on top of something", ent.Defname, x, y)
	}
	rule, ok := level.spawn(ent)
	if !ok {
		return fmt.Sprintf("new %s at %d,%d isn't where the level spawns anything", ent.Defname, x, y)
	}
	if ent.Stats != nil {
		fresh := status.MakeInst(def)
		fresh.OnBegin()
		if ap := max(fresh.ApCur(), rule.Ap); ent.Stats.HpCur() > fresh.HpCur() || ent.Stats.ApCur() > ap {
			return fmt.Sprintf("new %s at %d,%d has %d Hp and %d Ap, more than %d and %d", ent.Defname, x, y,
				ent.Stats.HpCur(), ent.Stats.ApCur(), fresh.HpCur(), ap)
		}
	}
	return ""
}

// entityBase returns the stats that the definition of defname gives an
// entity, and whether there is one.
func entityBase(defname string) (status.Base, bool) {
	if !slices.Contains(base.GetAllNamesInRegistry("entities"), defname) {
		return status.Base{}, false
	}
	ent := Entity{Defname: defname}
	base.GetObject("entities", &ent)
	return ent.Base, true
}

// inSpawnPoint says whether ent is in one of the house's spawn points.
func (g *Game) inSpawnPoint(ent *Entity) bool {
	x, y := ent.Pos()
	for _, sp := range g.House.Floors[0].Spawns {
		fx, fy := sp.FPos()
		sx, sy := int(fx), int(fy)
		dx, dy := sp.Dims()
		if x >= sx && x < sx+dx && y >= sy && y < sy+dy {
			return true
		}
	}
	return false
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

// turnStartStream is the stream of a turn's dice that the level rolls when the
// turn starts, its actions roll the ones from 0 on.
const turnStartStream = 1 << 63

// turnStartRand gives the level's rules the dice of the turn that's starting.
// Online the server picked them before the turn, so the player can't roll
// again by starting it over.
func (g *Game) turnStartRand() {
	if g.net.key == "" {
		return
	}
	turn := g.Turn - 1 // the server counts from 0
	if turn < 0 || turn >= len(g.net.seeds) {
		base.Error().Printf("The server didn't pick the dice for turn %d", turn)
		return
	}
	g.Rand = rand.NewPCG(g.net.seeds[turn], turnStartStream)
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
// that isn't in fixed shouldn't be there, so it dies, or goes if it can't.
func (g *Game) putBack(fixed map[EntityId]*Entity) {
	var kept []*Entity
	for _, ent := range g.Ents {
		fix := fixed[ent.Id]
		if fix == nil && ent.Stats == nil {
			if g.viewer != nil {
				g.viewer.RemoveDrawable(ent)
			}
			continue
		}
		kept = append(kept, ent)
		if fix == nil {
			ent.Stats.SetHp(0)
			continue
		}
		if fix.Defname != ent.Defname {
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
	g.Ents = kept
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
