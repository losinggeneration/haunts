package game

import (
	"testing"

	"github.com/aarzilli/golua/lua"
)

func TestNetReplay(t *testing.T) {
	for _, tc := range []struct {
		name   string
		replay string
		ok     bool
		x      int // how far the replay got
	}{
		{"through", "", true, 2},
		{"error", "error('no')", false, 1},
		{"from Go", "Fail()", false, 1},
		{"endless", "while true do end", false, 1},
		{"bad data", "local exec = {} x = exec.Target.Side", false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			L := newTestState(t)
			L.Register("Replay", netReplayFunc)
			L.Register("Fail", func(L *lua.State) int {
				LuaDoError(L, "failed")
				return 0
			})
			LuaSetExecutionLimit(L, 100000)
			// The turn still gets checked after the replay, whatever happened in it.
			err := LuaDoString(L, "ok = Replay(function() x = 1 "+tc.replay+" x = 2 end) checked = 1")
			if err != nil {
				t.Fatalf("the replay took the rest with it: %v", err)
			}
			L.GetGlobal("ok")
			ok := L.ToBoolean(-1)
			L.Pop(1)
			if ok != tc.ok || globalInt(L, "x") != tc.x || globalInt(L, "checked") != 1 {
				t.Errorf("ok = %t, x = %d, checked = %d; want %t, %d, 1", ok, globalInt(L, "x"), globalInt(L, "checked"), tc.ok, tc.x)
			}
		})
	}
}
