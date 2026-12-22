package base

import (
	"bytes"
	"encoding/gob"
	"path/filepath"
	"testing"
)

type thing struct {
	Name string
	Data []byte
}

func TestStoreVals(t *testing.T) {
	SetDatadir(t.TempDir())
	if got := GetStoreVal("netid"); got != "" {
		t.Errorf("got %q from an empty store", got)
	}
	SetStoreVal("netid", "123")
	SetStoreVal("other", "x")
	SetStoreVal("other", "y")
	if a, b := GetStoreVal("netid"), GetStoreVal("other"); a != "123" || b != "y" {
		t.Errorf("got %q and %q, want 123 and y", a, b)
	}
}

func TestSaveAndLoad(t *testing.T) {
	SetDatadir(t.TempDir())
	want := thing{"Bosch", []byte{0, 255}}
	check := func(t *testing.T, got thing, err error) {
		t.Helper()
		if err != nil || got.Name != want.Name || string(got.Data) != string(want.Data) {
			t.Errorf("got %v, %v, want %v", got, err, want)
		}
	}
	t.Run("json", func(t *testing.T) {
		path := filepath.Join(GetDataDir(), "thing.json")
		if err := SaveJson(path, want); err != nil {
			t.Fatal(err)
		}
		var got thing
		err := LoadJson(path, &got)
		check(t, got, err)
	})
	t.Run("gob", func(t *testing.T) {
		path := filepath.Join(GetDataDir(), "thing.gob")
		if err := SaveGob(path, want); err != nil {
			t.Fatal(err)
		}
		var got thing
		err := LoadGob(path, &got)
		check(t, got, err)
	})
	t.Run("base64", func(t *testing.T) {
		str, err := ToGobToBase64(want)
		if err != nil {
			t.Fatal(err)
		}
		var got thing
		err = FromBase64FromGob(&got, str)
		check(t, got, err)
	})
	t.Run("missing file", func(t *testing.T) {
		var got thing
		if LoadJson(filepath.Join(GetDataDir(), "nope"), &got) == nil || LoadGob(filepath.Join(GetDataDir(), "nope"), &got) == nil {
			t.Error("got no error")
		}
	})
	t.Run("not base64", func(t *testing.T) {
		var got thing
		if FromBase64FromGob(&got, "***") == nil {
			t.Error("got no error")
		}
	})
}

func TestTryRelative(t *testing.T) {
	for _, tc := range []struct{ base, target, want string }{
		{"/data", "/data/ui/x.png", "ui/x.png"},
		{"/data/ui", "/data/x.png", "../x.png"},
		{"/data", "ui/x.png", "ui/x.png"},
	} {
		if got := TryRelative(tc.base, tc.target); got != tc.want {
			t.Errorf("TryRelative(%q, %q) = %q, want %q", tc.base, tc.target, got, tc.want)
		}
	}
}

// A saved Path is loaded relative to the data dir of whoever loads it, which
// is how a game state from one player's computer works on the other's.
func TestPathGobFollowsDatadir(t *testing.T) {
	SetDatadir(t.TempDir())
	var buf bytes.Buffer
	saved := Path(filepath.Join(GetDataDir(), "ais", "minions.lua"))
	if err := gob.NewEncoder(&buf).Encode(saved); err != nil {
		t.Fatal(err)
	}
	SetDatadir(t.TempDir())
	var got Path
	if err := gob.NewDecoder(&buf).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if want := Path(filepath.Join(GetDataDir(), "ais", "minions.lua")); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
