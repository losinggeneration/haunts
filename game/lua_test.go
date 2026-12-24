package game

import (
	"testing"

	"github.com/MobRulesGames/haunts/base"
	"github.com/aarzilli/golua/lua"
)

func newTestState(t *testing.T) *lua.State {
	t.Helper()
	base.SetDatadir(t.TempDir()) // for the log
	L := LuaNewState()
	t.Cleanup(L.Close)
	return L
}

func globalInt(L *lua.State, name string) int {
	L.GetGlobal(name)
	defer L.Pop(1)
	return L.ToInteger(-1)
}

func TestLuaDoString(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		wantErr bool
		want    int // value of x afterwards
	}{
		{name: "ok", code: "x = 3", want: 3},
		{name: "syntax error", code: "x = = 3", wantErr: true},
		{name: "runtime error", code: "x = 1 error('no') x = 2", wantErr: true, want: 1},
		{name: "endless loop", code: "x = 1 while true do end", wantErr: true, want: 1},
		{name: "no programs", code: "x = 1 os.execute('true') x = 2", wantErr: true, want: 1},
		{name: "no files", code: "x = 1 io.open('x') x = 2", wantErr: true, want: 1},
		{name: "no file loading", code: "x = 1 dofile('x') x = 2", wantErr: true, want: 1},
		{name: "no modules", code: "x = 1 require('x') x = 2", wantErr: true, want: 1},
		{name: "strings and math", code: "x = math.max(string.len('ab'), 1)", want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			L := newTestState(t)
			LuaSetExecutionLimit(L, 10000)
			if err := LuaDoString(L, tt.code); (err != nil) != tt.wantErr {
				t.Errorf("err = %v, want an error: %t", err, tt.wantErr)
			}
			if got := globalInt(L, "x"); got != tt.want {
				t.Errorf("x = %d, want %d", got, tt.want)
			}
		})
	}
}

// Errors have to keep working after the first one.
func TestLuaDoErrorRepeatedly(t *testing.T) {
	L := newTestState(t)
	L.PushGoClosure(func(L *lua.State) int {
		LuaDoError(L, "bad parameters")
		return 0
	})
	L.SetGlobal("fail")
	for i := range 500 {
		LuaSetExecutionLimit(L, 10000)
		if err := LuaDoString(L, "fail() reached = 1"); err == nil {
			t.Fatalf("call %d didn't fail", i)
		}
	}
	if L.GetTop() != 0 {
		t.Errorf("the errors left %d values on the stack", L.GetTop())
	}
	if globalInt(L, "reached") != 0 {
		t.Error("the script went on after an error")
	}
	LuaSetExecutionLimit(L, 10000)
	if err := LuaDoString(L, "while true do end"); err == nil {
		t.Error("the execution limit is gone")
	}
	LuaSetExecutionLimit(L, 10000)
	if err := LuaDoString(L, "x = 5"); err != nil || globalInt(L, "x") != 5 {
		t.Errorf("a working script fails after the errors: %v", err)
	}
}

func TestLuaDoStringKeepsGoPanics(t *testing.T) {
	L := newTestState(t)
	L.PushGoClosure(func(L *lua.State) int { panic("bug") })
	L.SetGlobal("f")
	defer func() {
		if r := recover(); r != "bug" {
			t.Errorf("recovered %v, want the original panic", r)
		}
	}()
	_ = LuaDoString(L, "f()")
	t.Error("the panic was swallowed")
}
