package game

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/MobRulesGames/haunts/base"
	"github.com/MobRulesGames/haunts/game/status"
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
	var ts struct {
		Game  gameBytes
		Store []byte
	}
	if err := base.FromBase64FromGob(&ts, state); err != nil {
		return nil, err
	}
	var g gameDataGobbable
	if err := gob.NewDecoder(bytes.NewReader(ts.Game)).Decode(&g); err != nil {
		return nil, err
	}
	return &g, nil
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
