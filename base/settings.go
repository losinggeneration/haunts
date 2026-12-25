package base

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync/atomic"
)

// Settings are the player's choices that last from one run to the next.
// They're kept per user, away from the data directory, which might not be
// writable.
type Settings struct {
	Fullscreen bool

	// The size of the window when it isn't full screen.
	Width, Height int

	// Whether the title art shows behind the house during a game.
	Backdrop bool

	// Story is how far through the story each side has got, Intruders and
	// Denizens, as the last chapter won.  The one after it is open next.
	Story map[string]int
}

// DefaultSettings are used for anything that hasn't been saved yet.
var DefaultSettings = Settings{Width: 1024, Height: 750}

// The game draws on one thread and changes settings on another.
var settings atomic.Pointer[Settings]

// GetSettings returns the current settings.
func GetSettings() Settings {
	if s := settings.Load(); s != nil {
		return *s
	}
	return DefaultSettings
}

// LoadSettings reads the settings saved for this user.
func LoadSettings() {
	s := loadSettings(settingsPath())
	settings.Store(&s)
}

// SetSettings changes the settings and saves them for next time.
func SetSettings(s Settings) {
	settings.Store(&s)
	if err := saveSettings(settingsPath(), s); err != nil {
		Warn().Printf("Unable to save the settings: %v", err)
	}
}

// settingsPath returns where this user's settings go, or "" if there is no
// such place.
func settingsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "haunts", "settings.json")
}

// loadSettings reads the settings in path, keeping the defaults for anything
// that's missing or can't be used.
func loadSettings(path string) Settings {
	s := DefaultSettings
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			Warn().Printf("Unable to read the settings: %v", err)
		}
		return s
	}
	if err := json.Unmarshal(data, &s); err != nil {
		Warn().Printf("Unable to read the settings in %s: %v", path, err)
		return DefaultSettings
	}
	if s.Width <= 0 || s.Height <= 0 {
		s.Width, s.Height = DefaultSettings.Width, DefaultSettings.Height
	}
	return s
}

func saveSettings(path string, s Settings) error {
	if path == "" {
		return errors.New("there's nowhere to keep them")
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
