package game

import (
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/MobRulesGames/haunts/base"
	"github.com/MobRulesGames/haunts/gui"
)

// The story is played against the computer, through each side's chapters
// in order, like a campaign per side.  Each chapter opens once the one
// before it is won on that side.  The tutorials are there for anyone who
// wants them, but don't stand in the way.

// story is the side and level of a game played as part of the story.
type story struct {
	side, script string
}

// The chooser every level asks which side the player wants with.  In the
// story that's already known.
const storySideChooser = "ui/start/versus/side.json"

// storyTutorial is the tutorial for each side.
var storyTutorial = map[string]string{
	"Intruders": "Tutorial01.lua",
	"Denizens":  "Tutorial02.lua",
}

// storyChapter returns the chapter a level script is, or 0 if it isn't one.
func storyChapter(script string) int {
	var n int
	if _, err := fmt.Sscanf(script, "Lvl%d.lua", &n); err != nil {
		return 0
	}
	return n
}

// storyOpen says if script can be played once chapter won is the last one
// won.  Anything that isn't a chapter is always open.
func storyOpen(script string, won int) bool {
	return storyChapter(script) <= won+1
}

// storyLevels picks side's tutorial and every chapter out of all the levels,
// tutorial first, then the chapters in order.
func storyLevels(all []OptionBasic, side string) []OptionBasic {
	var levels []OptionBasic
	for _, ob := range all {
		if storyChapter(ob.Id) > 0 || ob.Id == storyTutorial[side] {
			levels = append(levels, ob)
		}
	}
	slices.SortStableFunc(levels, func(a, b OptionBasic) int {
		return storyChapter(a.Id) - storyChapter(b.Id)
	})
	return levels
}

// victor returns the side the victory dialog at p is for, or "" if it isn't
// one.  Every level names them the same way.
func victor(p string) string {
	name := strings.ToLower(path.Base(filepath.ToSlash(p)))
	for _, side := range []string{"Intruders", "Denizens"} {
		if strings.HasSuffix(name, "victory_"+strings.ToLower(side)+".json") {
			return side
		}
	}
	return ""
}

// won keeps that s's chapter was won, so the next one opens.
func (s *story) won() {
	n := storyChapter(s.script)
	settings := base.GetSettings()
	if n <= settings.Story[s.side] {
		return
	}
	settings.Story = maps.Clone(settings.Story)
	if settings.Story == nil {
		settings.Story = map[string]int{}
	}
	settings.Story[s.side] = n
	base.SetSettings(settings)
	base.Log().Printf("Story: %s won chapter %d", s.side, n)
}

// InsertStoryMenu asks which side to play the story as, then which of that
// side's chapters.
func InsertStoryMenu(ui gui.WidgetParent) error {
	var sides []OptionBasic
	err := base.LoadAndProcessObject(filepath.Join(base.GetDataDir(), filepath.FromSlash(storySideChooser)), "json", &sides)
	if err != nil {
		return err
	}
	sides = slices.DeleteFunc(sides, func(ob OptionBasic) bool { return storyTutorial[ob.Id] == "" })
	return insertChooser(ui, sides, nil, func(side string) {
		if err := insertStoryLevels(ui, side); err != nil {
			base.Error().Printf("Unable to make the story's chapters: %v", err)
		}
	}, InsertStartMenu)
}

func insertStoryLevels(ui gui.WidgetParent, side string) error {
	var all []OptionBasic
	err := base.LoadAndProcessObject(filepath.Join(base.GetDataDir(), "ui", "start", "versus", "map_select.json"), "json", &all)
	if err != nil {
		return err
	}
	won := base.GetSettings().Story[side]
	return insertChooser(ui, storyLevels(all, side), func(id string) bool { return storyOpen(id, won) }, func(script string) {
		ui.AddChild(makeGamePanel(script, nil, nil, "", &story{side: side, script: script}))
	}, InsertStoryMenu)
}
