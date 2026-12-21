package game

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// This is how everything in a script's store gets saved, and how it gets to the
// other player in online games.
func TestLuaEncodeDecode(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value string
		check string // an expression with the decoded value as x
	}{
		{"nil", `nil`, `x == nil`},
		{"true", `true`, `x == true`},
		{"false", `false`, `x == false`},
		{"integer", `-42`, `x == -42`},
		{"fraction", `0.25`, `x == 0.25`},
		{"string", `"Bosch"`, `x == "Bosch"`},
		{"empty string", `""`, `x == ""`},
		{"binary string", `"a\000b\255"`, `x == "a\000b\255"`},
		{"string that looks like a number", `"42"`, `x == "42"`},
		{"empty table", `{}`, `type(x) == "table" and next(x) == nil`},
		{"array", `{"a", "b", "c"}`, `#x == 3 and x[1] == "a" and x[3] == "c"`},
		{"nested table", `{pos={X=1, Y=2}, [true]={{}}}`, `x.pos.X == 1 and x.pos.Y == 2 and #x[true] == 1`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			L := newTestState(t)
			if err := LuaDoString(L, "v = "+tc.value); err != nil {
				t.Fatal(err)
			}
			L.GetGlobal("v")
			top := L.GetTop()
			var buf bytes.Buffer
			if err := LuaEncodeValue(&buf, L, -1); err != nil {
				t.Fatal(err)
			}
			if got := L.GetTop(); got != top {
				t.Errorf("encoding left %d values on the stack", got-top)
			}
			if err := LuaDecodeValue(&buf, L, nil); err != nil {
				t.Fatal(err)
			}
			if got := L.GetTop(); got != top+1 {
				t.Errorf("decoding left %d values on the stack, want 1", got-top)
			}
			if buf.Len() != 0 {
				t.Errorf("%d bytes weren't used", buf.Len())
			}
			L.SetGlobal("x")
			if err := LuaDoString(L, "ok = ("+tc.check+") and 1 or 0"); err != nil {
				t.Fatal(err)
			}
			if globalInt(L, "ok") != 1 {
				t.Errorf("not true: %s", tc.check)
			}
		})
	}
}

func TestLuaEncodeFunctionFails(t *testing.T) {
	L := newTestState(t)
	L.GetGlobal("print")
	if err := LuaEncodeValue(&bytes.Buffer{}, L, -1); err == nil {
		t.Error("got no error")
	}
}

func TestLuaDecodeTruncated(t *testing.T) {
	L := newTestState(t)
	if err := LuaDoString(L, `v = {a="text", b={1, true}}`); err != nil {
		t.Fatal(err)
	}
	L.GetGlobal("v")
	var buf bytes.Buffer
	if err := LuaEncodeValue(&buf, L, -1); err != nil {
		t.Fatal(err)
	}
	for n := range buf.Len() {
		if err := LuaDecodeValue(bytes.NewReader(buf.Bytes()[:n]), L, nil); err == nil {
			t.Errorf("got no error from the first %d of %d bytes", n, buf.Len())
		}
		L.SetTop(1)
	}
}

// Entities that are gone decode as nil, which Lua doesn't allow as a key.
func TestLuaDecodeNilKey(t *testing.T) {
	L := newTestState(t)
	var buf bytes.Buffer
	for _, v := range []any{
		luaEncTable,
		byte(1), luaEncNil, luaEncNumber, 1.0,
		byte(1), luaEncNumber, 5.0, luaEncNumber, 7.0,
		byte(0),
	} {
		if err := binary.Write(&buf, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	if err := LuaDecodeValue(&buf, L, nil); err != nil {
		t.Fatal(err)
	}
	L.SetGlobal("t")
	if err := LuaDoString(L, "x = t[5]"); err != nil {
		t.Fatal(err)
	}
	if got := globalInt(L, "x"); got != 7 {
		t.Errorf("t[5] = %d, want 7", got)
	}
}

func TestLuaPushEntityMissingValues(t *testing.T) {
	object := &Entity{entityDef: &entityDef{Name: "Rift", ObjectEnt: &ObjectEnt{}}}
	object.Id = 1
	removed := &Entity{entityDef: &entityDef{Name: "Teen", ExplorerEnt: &ExplorerEnt{}}}
	removed.Id = 2
	g := &Game{}
	g.Ents = []*Entity{object}
	object.game, removed.game = g, g

	tests := []struct {
		name string
		ent  *Entity
		cond string
	}{
		{"object has no stats", object, `x.HpCur == nil and x.ApMax == nil and x.Conditions == nil`},
		{"object still has a side", object, `x.Side.Object`},
		{"removed entity keeps its name", removed, `x.Name == "Teen"`},
		{"removed entity has nothing else", removed, `x.HpCur == nil and x.Side == nil and x.Pos == nil`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			L := newTestState(t)
			LuaPushEntity(L, tt.ent)
			L.SetGlobal("x")
			if err := LuaDoString(L, "assert("+tt.cond+")"); err != nil {
				t.Errorf("not true: %s", tt.cond)
			}
		})
	}
}
