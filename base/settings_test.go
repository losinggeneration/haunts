package base

import (
	"os"
	"path/filepath"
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
		{"everything", `{"Fullscreen": true, "Width": 1280, "Height": 938, "Backdrop": true}`, Settings{true, 1280, 938, true}},
		{"some", `{"Backdrop": true}`, Settings{false, 1024, 750, true}},
		{"broken", `{"Fullscreen": tru`, DefaultSettings},
		{"no size", `{"Fullscreen": true, "Width": 0, "Height": -3}`, Settings{true, 1024, 750, false}},
		{"from a newer version", `{"Width": 800, "Height": 600, "Shiny": 7}`, Settings{false, 800, 600, false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if tt.file != "" {
				if err := os.WriteFile(path, []byte(tt.file), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if got := loadSettings(path); got != tt.want {
				t.Errorf("loadSettings() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSaveSettings(t *testing.T) {
	SetDatadir(t.TempDir())
	path := filepath.Join(t.TempDir(), "not", "there", "yet", "settings.json")
	want := Settings{Fullscreen: true, Width: 1536, Height: 1125, Backdrop: true}
	if err := saveSettings(path, want); err != nil {
		t.Fatal(err)
	}
	if got := loadSettings(path); got != want {
		t.Errorf("got %+v back, want %+v", got, want)
	}
	if err := saveSettings("", want); err == nil {
		t.Error("saveSettings() with nowhere to save worked")
	}
}
