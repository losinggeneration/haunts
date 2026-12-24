package game

import (
	"github.com/MobRulesGames/haunts/base"
	"github.com/aarzilli/golua/lua"
)

// LuaNewState returns a state with the standard libraries and working error
// handling.  Scripts don't get to touch files or run programs, since the game
// state that comes from the other player online picks some of them.
//
// golua turns every Lua error into a Go panic from within the message handler,
// so Lua never gets to clean up. When that happens inside of a hook, which is
// how execution limits work, Lua ignores all hooks from then on. A normal
// message handler avoids that, and golua still returns the error.
func LuaNewState() *lua.State {
	L := lua.NewState()
	L.OpenLibs()
	L.MustDoString("io, os, dofile, loadfile, require, module, package = nil")
	L.MustDoString("golua_default_msghandler = debug.traceback")
	return L
}

// LuaSetExecutionLimit makes scripts fail once they have run for n
// instructions, and every n instructions after that until the limit is set
// again.
//
// State.SetExecutionLimit can't be used, it panics like LuaNewState describes.
func LuaSetExecutionLimit(L *lua.State, n int) {
	// This has to call sethook without going through a script, since a low limit
	// would already hit the rest of that script.
	L.GetGlobal("debug")
	L.GetField(-1, "sethook")
	L.Remove(-2)
	L.LoadString(`error("Lua execution limit exceeded")`)
	L.PushString("")
	L.PushInteger(int64(n))
	L.MustCall(3, 0)
}

// LuaDoError makes the running script fail as soon as the Go function that
// calls this returns.
func LuaDoError(L *lua.State, err_str string) {
	base.Error().Print(err_str)
	L.PushString(err_str)
	LuaSetExecutionLimit(L, 1)
}

// LuaDoString runs code and discards what it returns. If it fails the error is
// logged and returned. Unlike State.DoString it doesn't hide panics from the Go
// functions that code calls.
func LuaDoString(L *lua.State, code string) (err error) {
	top := L.GetTop()
	defer func() {
		switch r := recover().(type) {
		case nil:
		case *lua.LuaError:
			err = r
		default:
			panic(r)
		}
		if err != nil {
			L.SetTop(top)
			base.Error().Printf("Script failed: %v", err)
		}
	}()
	if L.LoadString(code) != 0 {
		return L.NewError(L.ToString(-1))
	}
	L.MustCall(0, 0)
	return nil
}
