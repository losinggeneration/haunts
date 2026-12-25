package base

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadSettings(t *testing.T) {
	SetDatadir(t.TempDir()) // for the log
	tests := []struct {
		name string
		file string // "" for no file at all
		want Settings
	}{
		{"nothing saved", "", DefaultSettings},
		{"everything", `{"Fullscreen": true, "Width": 1280, "Height": 938, "Backdrop": true}`, Settings{Fullscreen: true, Width: 1280, Height: 938, Backdrop: true}},
		{"some", `{"Backdrop": true}`, Settings{Width: 1024, Height: 750, Backdrop: true}},
		{"broken", `{"Fullscreen": tru`, DefaultSettings},
		{"no size", `{"Fullscreen": true, "Width": 0, "Height": -3}`, Settings{Fullscreen: true, Width: 1024, Height: 750}},
		{"from a newer version", `{"Width": 800, "Height": 600, "Shiny": 7}`, Settings{Width: 800, Height: 600}},
		{"story", `{"Story": {"Intruders": 3}}`, Settings{Width: 1024, Height: 750, Story: map[string]int{"Intruders": 3}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if tt.file != "" {
				if err := os.WriteFile(path, []byte(tt.file), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if got := loadSettings(path); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("loadSettings() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSaveSettings(t *testing.T) {
	SetDatadir(t.TempDir())
	path := filepath.Join(t.TempDir(), "not", "there", "yet", "settings.json")
	want := Settings{Fullscreen: true, Width: 1536, Height: 1125, Backdrop: true, Story: map[string]int{"Denizens": 2}}
	if err := saveSettings(path, want); err != nil {
		t.Fatal(err)
	}
	if got := loadSettings(path); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v back, want %+v", got, want)
	}
	if err := saveSettings("", want); err == nil {
		t.Error("saveSettings() with nowhere to save worked")
	}
}
