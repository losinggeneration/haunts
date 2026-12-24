package game

import (
	"math/rand/v2"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/MobRulesGames/haunts/base"
	"github.com/MobRulesGames/haunts/house"
)

// ComputerControls is true if an ai, not a player, plays side.
func (g *Game) ComputerControls(side Side) bool {
	var ai Ai
	switch side {
	case SideHaunt:
		ai = g.Ai.denizens
	case SideExplorers:
		ai = g.Ai.intruders
	}
	if ai == nil {
		return false
	}
	_, human := ai.(inactiveAi)
	return !human
}

// randomFreeCell picks a random unoccupied cell in spawns, every cell has the
// same chance.  With hidden it skips the cells the other side can see.
func (g *Game) randomFreeCell(spawns []*house.SpawnPoint, side Side, hidden bool) (x, y int, ok bool) {
	var other Side
	switch side {
	case SideExplorers:
		other = SideHaunt
	case SideHaunt:
		other = SideExplorers
	}
	count := 0
	for _, sp := range spawns {
		sx, sy := sp.Pos()
		sdx, sdy := sp.Dims()
		for cx := sx; cx < sx+sdx; cx++ {
			for cy := sy; cy < sy+sdy; cy++ {
				if g.IsCellOccupied(cx, cy) {
					continue
				}
				if hidden && g.TeamLos(other, cx, cy, 1, 1) {
					continue
				}
				count++
				if g.RandN(count) == 0 {
					x, y = cx, cy
				}
			}
		}
	}
	return x, y, count > 0
}

// spawnsMatching returns the spawn points whose names match pattern.
func (g *Game) spawnsMatching(pattern string) []*house.SpawnPoint {
	re, err := regexp.Compile(pattern)
	if err != nil {
		base.Error().Printf("Failed to compile regexp '%s': %v", pattern, err)
		return nil
	}
	var spawns []*house.SpawnPoint
	for _, sp := range g.House.Floors[0].Spawns {
		if re.MatchString(sp.Name) {
			spawns = append(spawns, sp)
		}
	}
	return spawns
}

// placeRandomly does what a player does in the entity placer: spends up to
// points on the roster and puts what it bought in the spawn points matching
// pattern.
func (g *Game) placeRandomly(names []string, costs []int, points int, pattern string) []*Entity {
	spawns := g.spawnsMatching(pattern)
	var placed []*Entity
	for range 100 {
		var affordable []int
		for i, cost := range costs {
			if cost <= points {
				affordable = append(affordable, i)
			}
		}
		if len(affordable) == 0 {
			break
		}
		i := affordable[g.RandN(len(affordable))]
		ent := MakeEntity(names[i], g)
		x, y, ok := g.randomFreeCell(spawns, ent.Side(), false)
		if !ok || !g.SpawnEntity(ent, x, y) {
			break
		}
		points -= costs[i]
		placed = append(placed, ent)
	}
	return placed
}

// dialogForComputer is true if the dialog at path is meant for a side the
// computer plays, going by its name.  Victories are for everyone, and the
// pass the computer dialogs make no sense against the computer.
func (g *Game) dialogForComputer(path string) bool {
	name := strings.ToLower(filepath.Base(path))
	switch {
	case strings.Contains(name, "victory"):
		return false
	case strings.HasPrefix(name, "pass_to_"):
		return g.ComputerControls(SideHaunt) || g.ComputerControls(SideExplorers)
	case strings.HasSuffix(name, "_denizens.json"):
		return g.ComputerControls(SideHaunt)
	case strings.HasSuffix(name, "_intruders.json"):
		return g.ComputerControls(SideExplorers)
	}
	return false
}

// randomDialogChoice picks one of the options in the dialog at path, or ""
// if it has none.
func randomDialogChoice(path string) string {
	ids := dialogChoices(path)
	if len(ids) == 0 {
		return ""
	}
	return ids[rand.IntN(len(ids))]
}

// dialogChoices returns what the dialog at path can be answered with, sorted.
func dialogChoices(path string) []string {
	var data dialogData
	err := base.LoadAndProcessObject(filepath.Join(base.GetDataDir(), path), "json", &data)
	if err != nil {
		base.Error().Printf("Unable to load dialog %s: %v", path, err)
		return nil
	}
	var ids []string
	for _, page := range data.Pages {
		for _, section := range page.Sections {
			if section.Id != "" {
				ids = append(ids, section.Id)
			}
		}
	}
	slices.Sort(ids) // the pages are in any order
	return ids
}
