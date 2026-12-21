package sound

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/jfreymuth/oggvorbis"
)

func TestCurveAt(t *testing.T) {
	c := curve{{0.2, 0}, {0.4, 1}, {0.8, 0.5}}
	for _, tc := range []struct {
		name  string
		curve curve
		x     float64
		want  float64
	}{
		{"no points", nil, 0.5, 1},
		{"before the first point", c, 0, 0},
		{"on a point", c, 0.4, 1},
		{"going up", c, 0.3, 0.5},
		{"going down", c, 0.6, 0.75},
		{"after the last point", c, 1, 0.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.curve.at(tc.x); math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("at(%v) = %v, want %v", tc.x, got, tc.want)
			}
		})
	}
}

func TestSpanPick(t *testing.T) {
	for _, s := range []span{{0, 0}, {500, 500}, {-1, 1}} {
		for range 100 {
			if got := s.pick(); got < s[0] || got > s[1] {
				t.Fatalf("%v.pick() = %v", s, got)
			}
		}
	}
}

func TestFindIgnoresCaseAndDoubleSlashes(t *testing.T) {
	want := &event{}
	events := eventMap{eventKey("Haunts/SFX/UI/Tick"): want}
	for _, name := range []string{"Haunts/SFX/UI/Tick", "Haunts/SFX/ui/tick", "Haunts//SFX/UI//Tick"} {
		if got, ok := events.find(name); !ok || got != want {
			t.Errorf("didn't find %q", name)
		}
	}
	if _, ok := events.find("Haunts/SFX/UI"); ok {
		t.Error("found an event that doesn't exist")
	}
}

// Not all of the audio was recovered, so files are allowed to be missing, but
// those that are there have to be playable and used by something.
func TestGameEvents(t *testing.T) {
	dir := filepath.Join("..", "data", "sound")
	events, err := loadEvents(filepath.Join(dir, "events.json"))
	if err != nil {
		t.Fatal(err)
	}
	used := make(map[string]bool)
	for name, e := range events {
		if len(e.Sounds) == 0 {
			t.Errorf("%s has no sounds", name)
		}
		for _, s := range e.Sounds {
			if len(s.Files) == 0 {
				t.Errorf("%s has a sound without files", name)
			}
			if s.Volume[1] <= 0 {
				t.Errorf("%s has a silent sound", name)
			}
			for _, f := range s.Files {
				used[filepath.Join(dir, f)] = true
			}
		}
	}
	err = filepath.WalkDir(dir, func(name string, d os.DirEntry, err error) error {
		if err != nil || filepath.Ext(name) != ".ogg" {
			return err
		}
		if !used[name] {
			t.Errorf("%s isn't used by any event", name)
		}
		f, err := os.Open(name)
		if err != nil {
			return err
		}
		defer f.Close()
		r, err := oggvorbis.NewReader(f)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			return nil
		}
		if n, err := r.Read(make([]float32, 1024)); n == 0 {
			t.Errorf("%s has no audio: %v", name, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
