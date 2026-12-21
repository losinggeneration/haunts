package game

import "testing"

func TestTextEntryDefault(t *testing.T) {
	var te TextEntry
	te.Entry.Default = "Anonymous"
	te.Think(0, 0, 0, 0, 1)
	if got := te.Text(); got != "Anonymous" {
		t.Errorf("text is %q, want the default", got)
	}

	te = TextEntry{}
	te.Entry.Default = "Anonymous"
	te.SetText("Bosch")
	te.Think(0, 0, 0, 0, 1)
	if got := te.Text(); got != "Bosch" {
		t.Errorf("text is %q, the default replaced what was set", got)
	}
}
