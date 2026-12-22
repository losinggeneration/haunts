package game

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"github.com/aarzilli/golua/lua"
)

const dataDir = "../data"

func dataFiles(t *testing.T, dir, ext string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(filepath.Join(dataDir, dir), func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && filepath.Ext(path) == ext {
			files = append(files, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

type dataDef struct {
	Name         string
	Ent_name     string
	Action       string
	Condition    string
	Conditions   []string
	Action_names []string
	ExplorerEnt  struct{ Gear_names []string }
}

func loadDefs(t *testing.T, dir string) map[string]dataDef {
	t.Helper()
	defs := make(map[string]dataDef)
	for _, path := range dataFiles(t, dir, ".json") {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var def dataDef
		if err := json.Unmarshal(data, &def); err != nil {
			t.Errorf("%s: %v", path, err)
			continue
		}
		defs[def.Name] = def
	}
	return defs
}

func TestDataNamesExist(t *testing.T) {
	entities := loadDefs(t, "entities")
	actions := loadDefs(t, "actions")
	conditions := loadDefs(t, "conditions")
	gear := loadDefs(t, "gear")
	check := func(user, kind, name string, defs map[string]dataDef) {
		if _, ok := defs[name]; name != "" && !ok {
			t.Errorf("%q refers to the %s %q, which doesn't exist", user, kind, name)
		}
	}

	for name, ent := range entities {
		for _, action := range ent.Action_names {
			check(name, "action", action, actions)
		}
		for _, g := range ent.ExplorerEnt.Gear_names {
			check(name, "gear", g, gear)
		}
	}
	for name, action := range actions {
		check(name, "entity", action.Ent_name, entities)
		for _, condition := range action.Conditions {
			// No entity has this action.
			if name != "Telepathic Coordination Old" {
				check(name, "condition", condition, conditions)
			}
		}
	}
	for name, g := range gear {
		check(name, "action", g.Action, actions)
		check(name, "condition", g.Condition, conditions)
	}
}

func TestDataPathsExist(t *testing.T) {
	missing := map[string]bool{
		"ais/basic.xgml":                true,
		"textures/computer_texture.png": true,
	}
	path := regexp.MustCompile(`"(?:Path|Sprite_path|[Aa]i_path)"\s*:\s*"([^"]+)"`)
	for _, file := range dataFiles(t, "", ".json") {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range path.FindAllStringSubmatch(string(data), -1) {
			if _, err := os.Stat(filepath.Join(dataDir, m[1])); err != nil && !missing[m[1]] {
				t.Errorf("%s: %v", file, err)
			}
		}
	}
}

func TestDataJsonParses(t *testing.T) {
	for _, file := range dataFiles(t, "", ".json") {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var v any
		if err := json.Unmarshal(data, &v); err != nil {
			t.Errorf("%s: %v", file, err)
		}
		// The font only has glyphs for ASCII (see gui.MakeDictionary).
		if i := strings.IndexFunc(string(data), func(r rune) bool { return r > unicode.MaxASCII }); i >= 0 {
			t.Errorf("%s: non-ASCII text at byte %d won't render", file, i)
		}
	}
}

func TestDataScriptsParse(t *testing.T) {
	// Nothing uses these.
	broken := map[string]bool{"cultist.lua": true, "Shrieker_ch05.lua": true}
	L := lua.NewState()
	defer L.Close()
	for _, dir := range []string{"ais", "scripts"} {
		for _, file := range dataFiles(t, dir, ".lua") {
			if broken[filepath.Base(file)] {
				continue
			}
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if L.LoadString(string(data)) != 0 {
				t.Errorf("%s: %s", file, strings.TrimSpace(L.ToString(-1)))
			}
			L.Pop(1)
		}
	}
}
