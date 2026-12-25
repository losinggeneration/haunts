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

	// Set once the player won it, so the next one is offered after it.
	finished bool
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
// one.  Every level names them the same way, and a tutorial's finale is a
// win for the side it teaches.
func victor(p string) string {
	name := strings.ToLower(path.Base(filepath.ToSlash(p)))
	for _, side := range []string{"Intruders", "Denizens"} {
		side_name := strings.ToLower(side) + ".json"
		if strings.HasSuffix(name, "victory_"+side_name) || strings.HasSuffix(name, "finale_tutorial_"+side_name) {
			return side
		}
	}
	return ""
}

// storyNext returns which of levels to offer after playing script: the one
// after it if it was finished, otherwise script again.
func storyNext(levels []OptionBasic, script string, finished bool) string {
	i := slices.IndexFunc(levels, func(ob OptionBasic) bool { return ob.Id == script })
	if finished && i >= 0 && i+1 < len(levels) {
		return levels[i+1].Id
	}
	return script
}

// menu puts up the side's chapters again after a game of s, with the next
// one to play picked.
func (s *story) menu(ui gui.WidgetParent) error {
	return insertStoryLevels(ui, s.side, s)
}

// won keeps that s was won, so the next chapter opens.
func (s *story) won() {
	s.finished = true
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
	return insertChooser(ui, sides, nil, "", func(side string) {
		if err := insertStoryLevels(ui, side, nil); err != nil {
			base.Error().Printf("Unable to make the story's chapters: %v", err)
		}
	}, InsertStartMenu)
}

// insertStoryLevels offers side's tutorial and chapters, with the one to
// play after last picked if there was a last game.
func insertStoryLevels(ui gui.WidgetParent, side string, last *story) error {
	var all []OptionBasic
	err := base.LoadAndProcessObject(filepath.Join(base.GetDataDir(), "ui", "start", "versus", "map_select.json"), "json", &all)
	if err != nil {
		return err
	}
	levels := storyLevels(all, side)
	var next string
	if last != nil {
		next = storyNext(levels, last.script, last.finished)
	}
	won := base.GetSettings().Story[side]
	return insertChooser(ui, levels, func(id string) bool { return storyOpen(id, won) }, next, func(script string) {
		ui.AddChild(makeGamePanel(script, nil, nil, "", &story{side: side, script: script}))
	}, InsertStoryMenu)
}
