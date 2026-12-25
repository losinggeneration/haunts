package game

import (
	"maps"
	"slices"
	"testing"

	"github.com/MobRulesGames/haunts/base"
)

func TestStoryOpen(t *testing.T) {
	tests := []struct {
		script string
		won    int
		want   bool
	}{
		{"Lvl01.lua", 0, true},
		{"Lvl02.lua", 0, false},
		{"Lvl02.lua", 1, true},
		{"Lvl03.lua", 1, false},
		{"Lvl10.lua", 9, true},
		{"Lvl01.lua", 10, true},
		{"Tutorial01.lua", 0, true},
		{"Tutorial02.lua", 0, true},
	}
	for _, tt := range tests {
		if got := storyOpen(tt.script, tt.won); got != tt.want {
			t.Errorf("storyOpen(%q, %d) = %v, want %v", tt.script, tt.won, got, tt.want)
		}
	}
}

func TestStoryLevels(t *testing.T) {
	var all []OptionBasic
	for _, id := range []string{"Lvl01.lua", "Lvl02.lua", "Lvl10.lua", "Tutorial01.lua", "Tutorial02.lua"} {
		all = append(all, OptionBasic{Id: id})
	}
	tests := []struct {
		side string
		want []string
	}{
		{"Intruders", []string{"Tutorial01.lua", "Lvl01.lua", "Lvl02.lua", "Lvl10.lua"}},
		{"Denizens", []string{"Tutorial02.lua", "Lvl01.lua", "Lvl02.lua", "Lvl10.lua"}},
	}
	for _, tt := range tests {
		var got []string
		for _, ob := range storyLevels(all, tt.side) {
			got = append(got, ob.Id)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("storyLevels(%s) = %v, want %v", tt.side, got, tt.want)
		}
	}
}

func TestVictor(t *testing.T) {
	tests := []struct {
		path, want string
	}{
		{"ui/dialog/Lvl01/Victory_Intruders.json", "Intruders"},
		{"ui/dialog/Lvl05/Lvl_05_Victory_Denizens.json", "Denizens"},
		{"ui/dialog/Lvl05/Lvl_05_Opening_Denizens.json", ""},
		{"ui/dialog/Lvl05/Lvl_05_Master_Attacked_Intruders.json", ""},
		{"ui/dialog/tutorial/Finale_Tutorial_Intruders.json", "Intruders"},
		{"ui/dialog/tutorial/Finale_Tutorial_Denizens.json", "Denizens"},
		{"ui/dialog/gave_up.json", ""},
	}
	for _, tt := range tests {
		if got := victor(tt.path); got != tt.want {
			t.Errorf("victor(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}

// Winning a chapter keeps it for next time, and never loses ground.
func TestStoryWon(t *testing.T) {
	base.SetDatadir(t.TempDir()) // for the log
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	base.SetSettings(base.DefaultSettings)
	steps := []struct {
		side, script string
		want         map[string]int
	}{
		{"Intruders", "Lvl01.lua", map[string]int{"Intruders": 1}},
		{"Denizens", "Lvl01.lua", map[string]int{"Intruders": 1, "Denizens": 1}},
		{"Intruders", "Lvl02.lua", map[string]int{"Intruders": 2, "Denizens": 1}},
		{"Intruders", "Lvl01.lua", map[string]int{"Intruders": 2, "Denizens": 1}},
		{"Denizens", "Tutorial02.lua", map[string]int{"Intruders": 2, "Denizens": 1}},
	}
	for _, step := range steps {
		(&story{side: step.side, script: step.script}).won()
		base.LoadSettings() // what the next run sees
		if got := base.GetSettings().Story; !maps.Equal(got, step.want) {
			t.Fatalf("after %s won %s: %v, want %v", step.side, step.script, got, step.want)
		}
	}
}

// After a story game the chapters come back with the next one to play
// picked: the one after it if it was won, otherwise the same one again.
func TestStoryNext(t *testing.T) {
	var levels []OptionBasic
	for _, id := range []string{"Tutorial01.lua", "Lvl01.lua", "Lvl02.lua", "Lvl10.lua"} {
		levels = append(levels, OptionBasic{Id: id})
	}
	tests := []struct {
		script   string
		finished bool
		want     string
	}{
		{"Tutorial01.lua", true, "Lvl01.lua"},
		{"Tutorial01.lua", false, "Tutorial01.lua"},
		{"Lvl01.lua", true, "Lvl02.lua"},
		{"Lvl02.lua", false, "Lvl02.lua"},
		{"Lvl10.lua", true, "Lvl10.lua"},
		{"Lvl05.lua", true, "Lvl05.lua"},
	}
	for _, tt := range tests {
		if got := storyNext(levels, tt.script, tt.finished); got != tt.want {
			t.Errorf("storyNext(%q, %v) = %q, want %q", tt.script, tt.finished, got, tt.want)
		}
	}
}
