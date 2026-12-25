package game

import (
	"encoding/json"
	"testing"
)

// Skipping gets through the story, but has to stop for anything that asks
// the player something.
func TestDialogSkip(t *testing.T) {
	const pages = `{"Pages": {
		"Start": {"Sections": [{"Next": "Two"}]},
		"Two":   {"Sections": [{"Next": "Ask"}]},
		"Ask":   {"Sections": [{"Id": "a", "Next": "After"}, {"Id": "b"}]},
		"After": {"Sections": [{"Next": "Last"}]},
		"Last":  {"Sections": [{}]},
		"Loop":  {"Sections": [{"Next": "Loop"}]}
	}}`
	var d dialogData
	if err := json.Unmarshal([]byte(pages), &d); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		from, want string
	}{
		{"Start", "Ask"},
		{"Two", "Ask"},
		{"Ask", "Ask"},
		{"After", ""},
		{"Last", ""},
		{"Loop", "Loop"},
	}
	for _, tt := range tests {
		if got := d.skip(tt.from); got != tt.want {
			t.Errorf("skip(%q) = %q, want %q", tt.from, got, tt.want)
		}
	}
}
