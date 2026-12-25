package game

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"

	"github.com/MobRulesGames/haunts/algorithm"
	"github.com/MobRulesGames/haunts/base"
	"github.com/MobRulesGames/haunts/game/hui"
	"github.com/MobRulesGames/haunts/game/status"
	"github.com/MobRulesGames/haunts/gui"
	"github.com/MobRulesGames/haunts/house"
	"github.com/MobRulesGames/haunts/mrgnet"
	"github.com/MobRulesGames/haunts/sound"
	"github.com/MobRulesGames/haunts/texture"
	"github.com/aarzilli/golua/lua"
	"github.com/go-gl/gl/v2.1/gl"
)

type gameScript struct {
	L *lua.State

	// Since the scripts can do anything they want sometimes we want make sure
	// certain things only run when the game is ready for them.
	sync chan struct{}
}

func (gs *gameScript) syncStart() {
	<-gs.sync
}

func (gs *gameScript) syncEnd() {
	gs.sync <- struct{}{}
}

func startGameScript(gp *GamePanel, path string, player *Player, data map[string]string, game_key mrgnet.GameKey) {
	// Clear out the panel, now the script can do whatever it wants
	player.Script_path = path
	gp.AnchorBox = gui.MakeAnchorBox(gui.Dims{Dx: 1024, Dy: 768})
	base.Log().Printf("startGameScript")
	if path != "" && !filepath.IsAbs(path) {
		path = filepath.Join(base.GetDataDir(), "scripts", filepath.FromSlash(path))
	}

	// The game script runs in a separate go routine and functions that need to
	// communicate with the game will do so via channels - DUH why did i even
	// write this comment?
	var prog []byte
	var err error
	if path != "" {
		prog, err = ioutil.ReadFile(path)
		if err != nil {
			base.Error().Printf("Unable to load game script file %s: %v", path, err)
			return
		}
	}
	gp.script = &gameScript{}
	base.Log().Printf("script = %p", gp.script)

	gp.script.L = LuaNewState()
	LuaSetExecutionLimit(gp.script.L, 25000)
	gp.script.L.NewTable()
	LuaPushSmartFunctionTable(gp.script.L, FunctionTable{
		"ChooserFromFile":                   func() { gp.script.L.PushGoClosure(chooserFromFile(gp)) },
		"StartScript":                       func() { gp.script.L.PushGoClosure(startScript(gp, player)) },
		"GameOnRound":                       func() { gp.script.L.PushGoClosure(doGameOnRound(gp)) },
		"SaveGameState":                     func() { gp.script.L.PushGoClosure(saveGameState(gp)) },
		"LoadGameState":                     func() { gp.script.L.PushGoClosure(loadGameState(gp)) },
		"DoExec":                            func() { gp.script.L.PushGoClosure(doExec(gp)) },
		"SelectEnt":                         func() { gp.script.L.PushGoClosure(selectEnt(gp)) },
		"FocusPos":                          func() { gp.script.L.PushGoClosure(focusPos(gp)) },
		"FocusZoom":                         func() { gp.script.L.PushGoClosure(focusZoom(gp)) },
		"SelectHouse":                       func() { gp.script.L.PushGoClosure(selectHouse(gp)) },
		"LoadHouse":                         func() { gp.script.L.PushGoClosure(loadHouse(gp)) },
		"SaveStore":                         func() { gp.script.L.PushGoClosure(saveStore(gp, player)) },
		"ShowMainBar":                       func() { gp.script.L.PushGoClosure(showMainBar(gp, player)) },
		"SpawnEntityAtPosition":             func() { gp.script.L.PushGoClosure(spawnEntityAtPosition(gp)) },
		"GetSpawnPointsMatching":            func() { gp.script.L.PushGoClosure(getSpawnPointsMatching(gp)) },
		"SpawnEntitySomewhereInSpawnPoints": func() { gp.script.L.PushGoClosure(spawnEntitySomewhereInSpawnPoints(gp)) },
		"IsSpawnPointInLos":                 func() { gp.script.L.PushGoClosure(isSpawnPointInLos(gp)) },
		"PlaceEntities":                     func() { gp.script.L.PushGoClosure(placeEntities(gp)) },
		"RoomAtPos":                         func() { gp.script.L.PushGoClosure(roomAtPos(gp)) },
		"SetLosMode":                        func() { gp.script.L.PushGoClosure(setLosMode(gp)) },
		"GetAllEnts":                        func() { gp.script.L.PushGoClosure(getAllEnts(gp)) },
		"DialogBox":                         func() { gp.script.L.PushGoClosure(dialogBox(gp)) },
		"PickFromN":                         func() { gp.script.L.PushGoClosure(pickFromN(gp)) },
		"SetGear":                           func() { gp.script.L.PushGoClosure(setGear(gp)) },
		"BindAi":                            func() { gp.script.L.PushGoClosure(bindAi(gp)) },
		"SetVisibility":                     func() { gp.script.L.PushGoClosure(setVisibility(gp)) },
		"EndPlayerInteraction":              func() { gp.script.L.PushGoClosure(endPlayerInteraction(gp)) },
		"GetLos":                            func() { gp.script.L.PushGoClosure(getLos(gp)) },
		"SetVisibleSpawnPoints":             func() { gp.script.L.PushGoClosure(setVisibleSpawnPoints(gp)) },
		"SetCondition":                      func() { gp.script.L.PushGoClosure(setCondition(gp)) },
		"SetPosition":                       func() { gp.script.L.PushGoClosure(setPosition(gp)) },
		"SetHp":                             func() { gp.script.L.PushGoClosure(setHp(gp)) },
		"SetAp":                             func() { gp.script.L.PushGoClosure(setAp(gp)) },
		"RemoveEnt":                         func() { gp.script.L.PushGoClosure(removeEnt(gp)) },
		"PlayAnimations":                    func() { gp.script.L.PushGoClosure(playAnimations(gp)) },
		"PlayMusic":                         func() { gp.script.L.PushGoClosure(playMusic(gp)) },
		"StopMusic":                         func() { gp.script.L.PushGoClosure(stopMusic(gp)) },
		"SetMusicParam":                     func() { gp.script.L.PushGoClosure(setMusicParam(gp)) },
		"PlaySound":                         func() { gp.script.L.PushGoClosure(playSound(gp)) },
		"SetWaypoint":                       func() { gp.script.L.PushGoClosure(setWaypoint(gp)) },
		"RemoveWaypoint":                    func() { gp.script.L.PushGoClosure(removeWaypoint(gp)) },
		"Rand":                              func() { gp.script.L.PushGoClosure(randFunc(gp)) },
		"Sleep":                             func() { gp.script.L.PushGoClosure(sleepFunc(gp)) },
		"EndGame":                           func() { gp.script.L.PushGoClosure(endGameFunc(gp)) },
	})
	gp.script.L.SetMetaTable(-2)
	gp.script.L.SetGlobal("Script")

	gp.script.L.NewTable()
	LuaPushSmartFunctionTable(gp.script.L, FunctionTable{
		"Active": func() {
			gp.script.L.PushGoClosure(
				func(L *lua.State) int {
					L.PushBoolean(game_key != "")
					return 1
				})
		},
		"Side":                func() { gp.script.L.PushGoClosure(netSideFunc(gp)) },
		"UpdateState":         func() { gp.script.L.PushGoClosure(updateStateFunc(gp)) },
		"UpdateExecs":         func() { gp.script.L.PushGoClosure(updateExecsFunc(gp, "UpdateExecs", false)) },
		"GameOver":            func() { gp.script.L.PushGoClosure(updateExecsFunc(gp, "GameOver", true)) },
		"Wait":                func() { gp.script.L.PushGoClosure(netWaitFunc(gp)) },
		"LatestStateAndExecs": func() { gp.script.L.PushGoClosure(netLatestStateAndExecsFunc(gp)) },
		"CheckTurn":           func() { gp.script.L.PushGoClosure(netCheckTurnFunc(gp)) },
		"Replay":              func() { gp.script.L.PushGoClosure(netReplayFunc) },
	})
	gp.script.L.SetMetaTable(-2)
	gp.script.L.SetGlobal("Net")

	registerUtilityFunctions(gp.script.L)
	if player.Lua_store != nil {
		loadGameStateRaw(gp, gp.script.L, player.Game_state)
		err := LuaDecodeTable(bytes.NewBuffer(player.Lua_store), gp.script.L, gp.game)
		if err != nil {
			base.Warn().Printf("Error decoding lua state: %v", err)
		}
		gp.script.L.SetGlobal("store")
	} else {
		gp.script.L.NewTable()
		gp.script.L.SetGlobal("store")
	}

	if game_key == "" {
		err := LuaDoString(gp.script.L, string(prog))
		if err != nil {
			base.Error().Printf("There was an error running script %s:\n%s", path, prog)
		}
	}

	gp.script.sync = make(chan struct{})
	base.Log().Printf("Sync: %p", gp.script.sync)

	// if resp.Game.Denizens_id ==
	go func() {
		var seeds []uint64
		if game_key != "" {
			var net_id mrgnet.NetId
			fmt.Sscanf(base.GetStoreVal("netid"), "%d", &net_id)
			var req mrgnet.StatusRequest
			req.Game_key = game_key
			req.Id = net_id
			var resp mrgnet.StatusResponse
			if err := mrgnet.DoAction("status", req, &resp); err != nil {
				base.Error().Printf("Unable to get the game: %v", err)
				return
			}

			// The server only knows which level this is, everyone runs their own
			// copy of its script.  Running the one that the other player sent
			// would run whatever they wanted to on this computer.
			if resp.Game != nil {
				seeds = resp.Game.Seeds
				if resp.Game.Script == "" {
					var req mrgnet.UpdateGameRequest
					req.Id = net_id
					req.Game_key = game_key
					req.Script = filepath.Base(path)
					var resp mrgnet.UpdateGameResponse
					err := mrgnet.DoAction("update", req, &resp)
					if err != nil {
						base.Error().Printf("Unable to make initial update: %v", err)
						return
					}
				} else {
					if !onlineLevels[resp.Game.Script] {
						base.Error().Printf("This game is on a level that can't be played online: %q", resp.Game.Script)
						return
					}
					path = filepath.Join(base.GetDataDir(), "scripts", resp.Game.Script)
					if prog, err = os.ReadFile(path); err != nil {
						base.Error().Printf("Unable to load game script file %s: %v", path, err)
						return
					}
				}
				err := LuaDoString(gp.script.L, string(prog))
				if err != nil {
					base.Error().Printf("There was an error running script %s:\n%s", path, prog)
					return
				}
				if len(resp.Game.Execs) > 0 {
					// Continue from how things were at the end of the last turn.
					state := string(resp.Game.After[len(resp.Game.Execs)-1])
					gp.script.syncStart()
					loadGameStateRaw(gp, gp.script.L, state)
					gp.game.net.game = resp.Game
					gp.game.net.key = game_key
					gp.game.Turn = len(resp.Game.Execs) + 1
					side := SideExplorers
					if net_id == resp.Game.Denizens_id {
						side = SideHaunt
					}
					gp.game.net.side = side
					gp.game.Side = side
					base.Log().Printf("Setting side to %d, Turn %d", side, gp.game.Turn)
					gp.script.syncEnd()

					// This has to know which side we're on.
					LuaDoString(gp.script.L, "if OnStartup then OnStartup() end")

					if (len(resp.Game.Execs)%2 == 1) == (side == SideExplorers) {
						gp.game.OnRound(false)
						// Minions and the like play on their own, from this turn on too.
						gp.game.activateAis()
					}
				}
			}
		}
		if gp.game == nil {
			gp.script.L.NewTable()
			for k, v := range data {
				gp.script.L.PushString(k)
				gp.script.L.PushString(v)
				gp.script.L.SetTable(-3)
			}
			gp.script.L.SetGlobal("__data")
			LuaSetExecutionLimit(gp.script.L, 250000)
			if player.No_init {
				gp.script.syncStart()
				loadGameStateRaw(gp, gp.script.L, player.Game_state)
				gp.game.script = gp.script
				gp.script.syncEnd()
			} else {
				if err := LuaDoString(gp.script.L, "Init(__data)"); err != nil {
					base.Error().Printf("Error running Init(): %v", err)
				}
				LuaDoString(gp.script.L, "if OnStartup then OnStartup() end")
				gp.game.activateAis()
			}
		}
		if gp.game == nil {
			base.Error().Printf("Script failed to load a house during Init().")
		} else {
			gp.game.net.key = game_key
			gp.game.net.seeds = seeds
			gp.game.comm.script_to_game <- nil
		}
	}()
}

func (gs *gameScript) OnRoundWaiting(g *Game) {
	g.Side = g.net.side
	g.Turn--
	go func() {
		// // round begins automatically
		// <-round_middle
		// for
		//   <-action stuff
		// <- round end
		// <- round end done
		// base.Log().Printf("Game script: %p", gs)
		// base.Log().Printf("Lua state: %p", gs.L)
		// LuaSetExecutionLimit(gs.L, 250000)
		// cmd := fmt.Sprintf("RoundStart(%t, %d)", g.Side == SideExplorers, (g.Turn+1)/2)
		// base.Log().Printf("cmd: '%s'", cmd)
		// LuaDoString(gs.L, cmd)

		// signals to the game that we're done with the startup stuff
		g.comm.script_to_game <- nil
		// base.Log().Printf("ScriptComm: Done with RoundStart")

		g.player_inactive = true
		_exec := <-g.comm.game_to_script
		if _exec != nil {
			panic("Got an exec when we shouldn't have gotten one.")
		}

		LuaSetExecutionLimit(gs.L, 250000)
		base.Log().Printf("Doing RoundEnd(%t, %d)", g.Side == SideExplorers, (g.Turn+1)/2)
		LuaDoString(gs.L, fmt.Sprintf("RoundEnd(%t, %d)", g.Side == SideExplorers, (g.Turn+1)/2))

		base.Log().Printf("ScriptComm: Starting the RoundEnd phase out")
		g.comm.script_to_game <- nil
		base.Log().Printf("ScriptComm: Starting the RoundEnd phase in")

		// Signal that we're done with the round end
		base.Log().Printf("ScriptComm: Done with the RoundEnd phase in")
		g.comm.script_to_game <- nil
		base.Log().Printf("ScriptComm: Done with the RoundEnd phase out")
	}()
}

// Runs RoundStart
// Lets the game know that the round middle can begin
// Runs RoundEnd
func (gs *gameScript) OnRound(g *Game) {
	base.Log().Printf("Launching script.RoundStart")
	if (g.Turn%2 == 1) != (g.Side == SideHaunt) {
		base.Log().Printf("SCRIPT: OnRoundWaiting")
		gs.OnRoundWaiting(g)
		return
	}
	g.turnStartRand()
	go func() {
		// // round begins automatically
		// <-round_middle
		// for
		//   <-action stuff
		// <- round end
		// <- round end done
		base.Log().Printf("Game script: %p", gs)
		base.Log().Printf("Lua state: %p", gs.L)
		LuaSetExecutionLimit(gs.L, 250000)
		cmd := fmt.Sprintf("RoundStart(%t, %d)", g.Side == SideExplorers, (g.Turn+1)/2)
		base.Log().Printf("cmd: '%s'", cmd)
		LuaDoString(gs.L, cmd)

		// signals to the game that we're done with the startup stuff
		g.comm.script_to_game <- nil
		base.Log().Printf("ScriptComm: Done with RoundStart")

		for {
			base.Log().Printf("ScriptComm: Waiting to verify action")
			_exec := <-g.comm.game_to_script
			base.Log().Printf("ScriptComm: Got exec: %v", _exec)
			if _exec == nil {
				base.Log().Printf("ScriptComm: No more exec: bailing")
				break
			}
			base.Log().Printf("ScriptComm: Verifying action")

			exec := _exec.(ActionExec)
			if vpath := exec.GetPath(); vpath != nil {
				LuaSetExecutionLimit(gs.L, 250000)
				exec.Push(gs.L, g)
				gs.L.NewTable()
				for i := range vpath {
					gs.L.PushInteger(int64(i + 1))
					_, x, y := g.FromVertex(vpath[i])
					LuaPushPoint(gs.L, x, y)
					gs.L.SetTable(-3)
				}
				base.Log().Printf("Pathlength: %d", len(vpath))
				gs.L.SetGlobal("__path")
				LuaPushEntity(gs.L, g.EntityById(exec.EntityId()))
				gs.L.SetGlobal("__ent")
				cmd = fmt.Sprintf("__truncate = OnMove(__ent, __path)")
				base.Log().Printf("cmd: '%s'", cmd)
				func() {
					defer func() {
						if r := recover(); r != nil {
							base.Error().Printf("OnMove(): %v", r)
						}
					}()
					LuaDoString(gs.L, cmd)
					gs.L.GetGlobal("__truncate")
					truncate := gs.L.ToInteger(-1)
					gs.L.Pop(1)
					base.Log().Printf("Truncating to length %d", truncate)
					exec.TruncatePath(truncate)
				}()
			}

			// The script uses random numbers as well, but not when this gets
			// replayed. So a replay needs to know where we were.
			g.nextActionRand()
			rng, err := g.Rand.MarshalBinary()
			if err != nil {
				base.Error().Printf("Unable to encode the random number generator: %v", err)
			}

			g.comm.script_to_game <- nil

			// The action is sent when it happens, and a nil is sent when it is done
			// being executed, we want to wait until then so that the game is in a
			// stable state before we do anything.
			<-g.comm.game_to_script
			base.Log().Printf("ScriptComm: Got action secondary")
			// Run OnAction here
			LuaSetExecutionLimit(gs.L, 250000)
			exec.Push(gs.L, g)
			str, err := base.ToGobToBase64([]ActionExec{exec})
			if err != nil {
				base.Error().Printf("Unable to encode exec: %v", err)
			} else {
				gs.L.PushString("__encoded")
				gs.L.PushString(str)
				gs.L.SetTable(-3)
				gs.L.PushString("__rand")
				gs.L.PushString(base64.StdEncoding.EncodeToString(rng))
				gs.L.SetTable(-3)
			}

			//      base.Log().Printf("exec: ", LuaStringifyParam(gs.L, -1))
			gs.L.SetGlobal("__exec")
			cmd = fmt.Sprintf("OnAction(%t, %d, %s)", g.Side == SideExplorers, (g.Turn+1)/2, "__exec")
			base.Log().Printf("cmd: '%s'", cmd)
			LuaDoString(gs.L, cmd)
			gs.L.PushNil()
			gs.L.SetGlobal("__exec") // so that later dialogs aren't recorded with it
			g.comm.script_to_game <- nil
			base.Log().Printf("ScriptComm: Done with OnAction")
		}

		LuaSetExecutionLimit(gs.L, 250000)
		LuaDoString(gs.L, fmt.Sprintf("RoundEnd(%t, %d)", g.Side == SideExplorers, (g.Turn+1)/2))

		base.Log().Printf("ScriptComm: Starting the RoundEnd phase out")
		g.comm.script_to_game <- nil
		base.Log().Printf("ScriptComm: Starting the RoundEnd phase in")

		// Signal that we're done with the round end
		base.Log().Printf("ScriptComm: Done with the RoundEnd phase in")
		g.comm.script_to_game <- nil
		base.Log().Printf("ScriptComm: Done with the RoundEnd phase out")
	}()
}

// Can be called occassionally and will allow a script to progress whenever
// it is ready
func (gp *GamePanel) scriptThinkOnce() {
	if gp.script.L == nil {
		return
	}
	done := false
	s := gp.script.sync
	for !done {
		select {
		// If a script has tried to run a function that requires running during
		// Think then it can run now and we'll wait for it to finish before
		// continuing.
		case s <- struct{}{}:
			<-s
		default:
			done = true
		}
	}
}

func startScript(gp *GamePanel, player *Player) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "StartScript", LuaString) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		script := L.ToString(-1)
		player.Script_path = script
		player.No_init = false
		gp.script.syncEnd()
		err := LuaDoString(gp.script.L, "Script.SaveStore()")
		gp.script.syncStart()
		if err != nil {
			base.Error().Printf("Unable to properly autosave.")
		}
		startGameScript(gp, script, player, nil, gp.game.net.key)
		return 0
	}
}

func selectHouse(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SelectHouse") {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		selector, output, err := MakeUiSelectMap(gp)
		if err != nil {
			base.Error().Printf("Error selecting map: %v", err)
			return 0
		}
		gp.AnchorBox.AddChild(selector, gui.Anchor{Wx: 0.5, Wy: 0.5, Bx: 0.5, By: 0.5})
		gp.script.syncEnd()

		name := <-output
		base.Log().Printf("Received '%s'", name)
		gp.script.syncStart()
		gp.AnchorBox.RemoveChild(selector)
		base.Log().Printf("Removed seletor")
		L.PushString(name)
		return 1
	}
}

type totalState struct {
	Game  **Game
	Store []byte
}

func saveGameState(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SaveGameState") {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()

		buf := bytes.NewBuffer(nil)
		L.GetGlobal("store")
		LuaEncodeValue(buf, L, -1)
		L.Pop(1)
		base.Log().Printf("SaveGameState-1: %d", buf.Len())
		ts := totalState{
			Game:  &gp.game,
			Store: buf.Bytes(),
		}
		str, err := base.ToGobToBase64(ts)
		if err != nil {
			base.Error().Printf("Error gobbing game state: %v", err)
			return 0
		}
		base.Log().Printf("SaveGameState-2: %d", len(str)-buf.Len())

		L.PushString(str)
		return 1
	}
}

func doGameOnRound(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "GameOnRound") {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		gp.game.OnRound(false)
		return 0
	}
}

func loadGameStateRaw(gp *GamePanel, L *lua.State, state string) {
	var viewer gui.Widget
	var hv_state house.HouseViewerState
	if gp.game != nil {
		viewer = gp.game.viewer
		hv_state = gp.game.viewer.GetState()
	}
	var ts totalState
	ts.Game = &gp.game
	err := base.FromBase64FromGob(&ts, state)
	if err != nil {
		base.Error().Printf("Error decoding game state: %v", err)
		return
	}
	// gp.game = ts.Game
	gp.game.script = gp.script
	if gp.game.net.fixState != "" && gp.game.net.fixState == state {
		gp.game.putBack(gp.game.net.fixEnts)
		gp.game.net.fixState, gp.game.net.fixEnts = "", nil
	}
	LuaDecodeValue(bytes.NewBuffer(ts.Store), L, gp.game)
	if false {
		L.GetGlobal("store")
		// Other side's store on the stack, with our store on top, we're going to
		// take every key/value pair from our store and put it into theirs, then
		// that one becomes ours.
		L.PushNil()
		for L.Next(-2) != 0 {
			// Stack: RemoteStore LocalStore K V
			L.Pop(1)
			// Stack: RemoteStore LocalStore K
			L.PushValue(-1)
			// Stack: RemoteStore LocalStore K K
			L.PushValue(-1)
			// Stack: RemoteStore LocalStore K K K
			L.GetTable(-4)
			// Stack: RemoteStore LocalStore K K V
			L.SetTable(-5)
			// Stack: RemoteStore LocalStore K
			// So we can call next and repeat this process
		}
		// Stack: UpdateRemoteStore LocalStore
		L.Pop(1)
	}
	L.SetGlobal("store")

	gp.AnchorBox.RemoveChild(viewer)
	base.Log().Printf("LoadGameStateRaw: Turn = %d, Side = %d", gp.game.Turn, gp.game.Side)
	gp.game.removeDead()

	for _, child := range gp.AnchorBox.GetChildren() {
		if o, ok := child.(*Overlay); ok {
			gp.AnchorBox.RemoveChild(o)
			break
		}
	}
	if viewer != nil {
		gp.game.viewer.SetState(hv_state)
	}
	gp.AnchorBox.AddChild(gp.game.viewer, gui.Anchor{Wx: 0.5, Wy: 0.5, Bx: 0.5, By: 0.5})
	gp.AnchorBox.AddChild(MakeOverlay(gp.game), gui.Anchor{Wx: 0.5, Wy: 0.5, Bx: 0.5, By: 0.5})
}

func loadGameState(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "LoadGameState", LuaString) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		loadGameStateRaw(gp, L, L.ToString(-1))
		return 0
	}
}

func doExec(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "DoExec", LuaTable) {
			return 0
		}
		base.Log().Printf("DEBUG: Listing Entities named 'Teen'...")
		for _, ent := range gp.game.Ents {
			if ent.Name == "Teen" {
				x, y := ent.Pos()
				base.Log().Printf("DEBUG: %p: (%d, %d)", ent, x, y)
			}
		}
		base.Log().Printf("DEBUG: Done")

		answers := readAnswers(L, -1)
		L.PushString("__encoded")
		L.GetTable(-2)
		str := L.ToString(-1)
		L.Pop(1)
		var execs []ActionExec
		base.Log().Printf("Decoding from: '%s'", str)
		err := base.FromBase64FromGob(&execs, str)
		if err != nil {
			base.Error().Printf("Error decoding exec: %v", err)
			return 0
		}
		if len(execs) != 1 {
			base.Error().Printf("Error decoding exec: Found %d execs instead of exactly 1.", len(execs))
			return 0
		}
		L.PushString("__rand")
		L.GetTable(-2)
		rng := L.ToString(-1)
		L.Pop(1)
		if gp.game.net.key != "" {
			// What the other player sent can't be trusted.
			gp.script.syncStart()
			problem := gp.game.checkExec(execs[0])
			if problem != "" {
				gp.game.net.problems = append(gp.game.net.problems, problem)
			} else {
				gp.game.nextActionRand()
			}
			gp.script.syncEnd()
			if problem != "" {
				base.Error().Printf("Skipping the other player's action: %s", problem)
				return 0
			}
		} else if rng != "" { // older games don't have it
			state, err := base64.StdEncoding.DecodeString(rng)
			if err == nil {
				gp.script.syncStart()
				err = gp.game.Rand.UnmarshalBinary(state)
				gp.script.syncEnd()
			}
			if err != nil {
				base.Error().Printf("Error decoding the random number generator: %v", err)
			}
		}
		base.Log().Printf("ScriptComm: Exec: %v", execs[0])
		gp.game.comm.script_to_game <- execs[0]
		base.Log().Printf("ScriptComm: Sent exec")
		<-gp.game.comm.game_to_script
		base.Log().Printf("ScriptComm: exec done")
		done := make(chan bool)
		gp.script.syncStart()
		go func() {
			for _, ent := range gp.game.Ents {
				// Objects like relics stay in another state once they were used.
				if ent.Side() == SideHaunt || ent.Side() == SideExplorers {
					ent.Sprite().Wait([]string{"ready", "killed"})
				}
			}
			done <- true
		}()
		gp.script.syncEnd()
		<-done

		if gp.game.net.key != "" {
			// The level's rules run here too, on the same dice that they had for the
			// other player, instead of us taking their word for what the rules did.
			// They see the action as it happened here, not the table that was sent.
			gp.script.syncStart()
			execs[0].Push(L, gp.game)
			cmd := fmt.Sprintf("OnAction(%t, %d, __exec)", gp.game.Side == SideExplorers, (gp.game.Turn+1)/2)
			gp.script.syncEnd()
			L.SetGlobal("__exec")
			gp.game.net.answers = answers
			LuaSetExecutionLimit(L, 250000)
			LuaDoString(L, cmd)
			gp.game.net.answers = nil
			L.PushNil()
			L.SetGlobal("__exec")
		}
		return 0
	}
}

func selectEnt(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SelectEnt", LuaEntity) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		ent := LuaToEntity(L, gp.game, -1)
		if ent == nil {
			base.Error().Printf("Tried to SelectEnt on a non-existent entity.")
			return 0
		}
		if ent.Side() != gp.game.Side {
			base.Error().Printf("Tried to SelectEnt on an entity that's not on the current side.")
			return 0
		}
		// Online that's only our own side, the rules select the other one's when
		// we replay their turn.
		if gp.game.net.key != "" && ent.Side() != gp.game.net.side {
			return 0
		}
		// Selecting moves the camera, which would show the player where the
		// computer's units are.
		if gp.game.ComputerControls(ent.Side()) {
			return 0
		}
		gp.game.SelectEnt(ent)
		return 0
	}
}

func focusPos(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "FocusPos", LuaPoint) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		x, y := LuaToPoint(L, -1)
		gp.game.viewer.Focus(float64(x), float64(y))
		return 0
	}
}

func focusZoom(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "FocusZoom", LuaFloat) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		gp.game.viewer.FocusZoom(L.ToNumber(-1))
		return 0
	}
}

func chooserFromFile(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "ChooserFromFile", LuaString) {
			return 0
		}
		if gp.story != nil && L.ToString(-1) == storySideChooser {
			pushStrings(L, []string{gp.story.side})
			return 1
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		path := filepath.Join(base.GetDataDir(), L.ToString(-1))
		chooser, done, err := makeChooserFromOptionBasicsFile(path)
		if err != nil {
			base.Error().Printf("Error making chooser: %v", err)
			return 0
		}
		gp.AnchorBox.AddChild(chooser, gui.Anchor{Wx: 0.5, Wy: 0.5, Bx: 0.5, By: 0.5})
		gp.script.syncEnd()

		res := <-done
		L.NewTable()
		for i, s := range res {
			L.PushInteger(int64(i + 1))
			L.PushString(s)
			L.SetTable(-3)
		}
		gp.script.syncStart()
		gp.AnchorBox.RemoveChild(chooser)
		return 1
	}
}

func loadHouse(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "LoadHouse", LuaString) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()

		name := L.ToString(-1)
		def := house.MakeHouseFromName(name)
		if def == nil || len(def.Floors) == 0 {
			base.Error().Printf("No house exists with the name '%s'.", name)
			return 0
		}
		gp.game = makeGame(def)
		gp.game.viewer.Edit_mode = true
		gp.game.script = gp.script
		base.Log().Printf("script = %p", gp.game.script)

		gp.AnchorBox = gui.MakeAnchorBox(gui.Dims{Dx: 1024, Dy: 768})
		gp.AnchorBox.AddChild(gp.game.viewer, gui.Anchor{Wx: 0.5, Wy: 0.5, Bx: 0.5, By: 0.5})
		gp.AnchorBox.AddChild(MakeOverlay(gp.game), gui.Anchor{Wx: 0.5, Wy: 0.5, Bx: 0.5, By: 0.5})

		base.Log().Printf("Done making stuff")
		return 0
	}
}

func showMainBar(gp *GamePanel, player *Player) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "ShowMainBar", LuaBoolean) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		show := L.ToBoolean(-1)

		// Remove it regardless of whether or not we want to hide it
		for _, child := range gp.AnchorBox.GetChildren() {
			if child == gp.main_bar {
				gp.AnchorBox.RemoveChild(child)
				break
			}
		}

		if show {
			var err error
			gp.main_bar, err = MakeMainBar(gp.game)
			if err != nil {
				LuaDoError(L, err.Error())
				return 0
			}
			gp.AnchorBox.AddChild(gp.main_bar, gui.Anchor{Wx: 0.5, Wy: 0, Bx: 0.5, By: 0})
			system, err := MakeSystemMenu(gp, player)
			if err != nil {
				LuaDoError(L, err.Error())
				return 0
			}
			gp.AnchorBox.AddChild(system, gui.Anchor{Wx: 1, Wy: 1, Bx: 1, By: 1})
		}
		return 0
	}
}

func spawnEntityAtPosition(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SpawnEntityAtPosition", LuaString, LuaPoint) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		name := L.ToString(-2)
		x, y := LuaToPoint(L, -1)
		ent := MakeEntity(name, gp.game)
		if gp.game.SpawnEntity(ent, x, y) {
			LuaPushEntity(L, ent)
		} else {
			L.PushNil()
		}
		return 1
	}
}

func getSpawnPointsMatching(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "GetSpawnPointsMatching", LuaString) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		spawn_pattern := L.ToString(-1)
		re, err := regexp.Compile(spawn_pattern)
		if err != nil {
			LuaDoError(L, fmt.Sprintf("Failed to compile regexp '%s': %v", spawn_pattern, err))
			return 0
		}
		L.NewTable()
		count := 0
		for _, sp := range gp.game.House.Floors[0].Spawns {
			if !re.MatchString(sp.Name) {
				continue
			}
			count++
			L.PushInteger(int64(count))
			LuaPushSpawnPoint(L, gp.game, sp)
			L.SetTable(-3)
		}
		return 1
	}
}

func spawnEntitySomewhereInSpawnPoints(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SpawnEntitySomewhereInSpawnPoints", LuaString, LuaArray, LuaBoolean) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		name := L.ToString(-3)
		hidden := L.ToBoolean(-1)
		L.Pop(1)

		ent := MakeEntity(name, gp.game)
		if ent == nil {
			base.Error().Printf("Cannot make an entity named '%s', no such thing.", name)
			return 0
		}
		var spawns []*house.SpawnPoint
		L.PushNil()
		for L.Next(-2) != 0 {
			if sp := LuaToSpawnPoint(L, gp.game, -1); sp != nil {
				spawns = append(spawns, sp)
			}
			L.Pop(1)
		}
		tx, ty, ok := gp.game.randomFreeCell(spawns, ent.Side(), hidden)
		if !ok {
			base.Error().Printf("Unable to find an available position to spawn %s", name)
			return 0
		}
		if gp.game.SpawnEntity(ent, tx, ty) {
			LuaPushEntity(L, ent)
		} else {
			L.PushNil()
		}
		return 1
	}
}

func isSpawnPointInLos(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "IsSpawnPointInLos", LuaSpawnPoint, LuaString) {
			return 0
		}
		spawn := LuaToSpawnPoint(L, gp.game, -2)
		side_str := L.ToString(-1)
		var in_los bool
		switch side_str {
		case "intruders":
			in_los = gp.game.TeamLos(SideExplorers, spawn.X, spawn.Y, spawn.Dx, spawn.Dy)
		case "denizens":
			in_los = gp.game.TeamLos(SideHaunt, spawn.X, spawn.Y, spawn.Dx, spawn.Dy)
		default:
			base.Error().Printf("Unexpected side in IsSpawnPointInLos: '%s'", side_str)
			return 0
		}
		L.PushBoolean(in_los)
		return 1
	}
}

func placeEntities(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "PlaceEntities", LuaString, LuaTable, LuaInteger, LuaInteger) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		L.PushNil()
		var names []string
		var costs []int
		for L.Next(-4) != 0 {
			L.PushInteger(1)
			L.GetTable(-2)
			names = append(names, L.ToString(-1))
			L.Pop(1)
			L.PushInteger(2)
			L.GetTable(-2)
			costs = append(costs, L.ToInteger(-1))
			L.Pop(2)
		}
		if len(names) > 0 {
			if side := MakeEntity(names[0], gp.game).Side(); gp.game.ComputerControls(side) {
				ents := gp.game.placeRandomly(names, costs, L.ToInteger(-1), L.ToString(-4))
				L.NewTable()
				for i := range ents {
					L.PushInteger(int64(i + 1))
					LuaPushEntity(L, ents[i])
					L.SetTable(-3)
				}
				return 1
			}
		}
		// Levels don't always move the camera to where the player places.
		if spawns := gp.game.spawnsMatching(L.ToString(-4)); len(spawns) > 0 {
			x, y := spawns[0].FPos()
			dx, dy := spawns[0].Dims()
			gp.game.viewer.Focus(x+float64(dx)/2, y+float64(dy)/2)
		}
		ep, done, err := MakeEntityPlacer(gp.game, names, costs, L.ToInteger(-2), L.ToInteger(-1), L.ToString(-4))
		if err != nil {
			base.Error().Printf("Unable to make entity placer: %v", err)
			return 0
		}
		gp.AnchorBox.AddChild(ep, gui.Anchor{Wx: 0, Wy: 0, Bx: 0, By: 0})
		for i, kid := range gp.AnchorBox.GetChildren() {
			base.Log().Printf("Kid[%d] = %s", i, kid.String())
		}
		gp.script.syncEnd()
		ents := <-done
		L.NewTable()
		for i := range ents {
			L.PushInteger(int64(i + 1))
			LuaPushEntity(L, ents[i])
			L.SetTable(-3)
		}
		gp.script.syncStart()
		gp.AnchorBox.RemoveChild(ep)
		return 1
	}
}

func roomAtPos(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "RoomAtPos", LuaPoint) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		x, y := LuaToPoint(L, -1)
		room, _, _ := gp.game.House.Floors[0].RoomFurnSpawnAtPos(x, y)
		for i, r := range gp.game.House.Floors[0].Rooms {
			if r == room {
				L.PushInteger(int64(i))
				return 1
			}
		}
		LuaDoError(L, fmt.Sprintf("Tried to get the room at position (%d,%d), but there is no room there.", x, y))
		return 0
	}
}

func getAllEnts(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "GetAllEnts") {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		L.NewTable()
		for i := range gp.game.Ents {
			L.PushInteger(int64(i + 1))
			LuaPushEntity(L, gp.game.Ents[i])
			L.SetTable(-3)
		}
		return 1
	}
}

func dialogBox(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if L.GetTop() == 1 {
			if !LuaCheckParamsOk(L, "DialogBox", LuaString) {
				return 0
			}
		} else {
			if !LuaCheckParamsOk(L, "DialogBox", LuaString, LuaTable) {
				return 0
			}
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		path := L.ToString(1)
		if gp.story != nil && victor(path) == gp.story.side {
			gp.story.won()
		}
		var args map[string]string
		if L.GetTop() > 1 {
			args = make(map[string]string)
			L.PushValue(2)
			L.PushNil()
			for L.Next(-2) != 0 {
				args[L.ToString(-2)] = L.ToString(-1)
				L.Pop(1)
			}
			L.Pop(1)
		}
		if gp.game.net.key != "" && replaying(L) {
			// The other player saw it already, and said how they answered it.
			pushStrings(L, gp.game.nextAnswer(path))
			return 1
		}
		if gp.game.dialogForComputer(path) {
			var choices []string
			if choice := randomDialogChoice(path); choice != "" {
				choices = []string{choice}
			}
			base.Log().Printf("Dialog %s answered by the computer", path)
			if gp.game.net.key != "" {
				recordAnswer(L, path, choices)
			}
			pushStrings(L, choices)
			return 1
		}
		box, output, err := MakeDialogBox(filepath.ToSlash(path), args)
		if err != nil {
			base.Error().Printf("Error making dialog: %v", err)
			return 0
		}
		gp.AnchorBox.AddChild(box, gui.Anchor{Wx: 0.5, Wy: 0.5, Bx: 0.5, By: 0.5})
		gp.script.syncEnd()

		var choices []string
		for choice := range output {
			choices = append(choices, choice)
		}
		base.Log().Printf("Dialog box press: %v", choices)

		gp.script.syncStart()
		gp.AnchorBox.RemoveChild(box)
		if gp.game.net.key != "" {
			recordAnswer(L, path, choices)
		}
		pushStrings(L, choices)
		return 1
	}
}

type iconWithText struct {
	Name string
	Icon texture.Object
	Data interface{}
}

func (c *iconWithText) Draw(hovered, selected, selectable bool, region gui.Region) {
	var f float64
	switch {
	case selected:
		f = 1.0
	case hovered || selectable:
		f = 0.6
	default:
		f = 0.4
	}
	gl.Color4d(f, f, f, 1)
	c.Icon.Data().RenderNatural(region.X, region.Y)
	if hovered && selectable {
		if selected {
			gl.Color4d(1, 0, 0, 0.3)
		} else {
			gl.Color4d(1, 0, 0, 1)
		}
		gl.Disable(gl.TEXTURE_2D)
		gl.Begin(gl.LINES)
		x := int32(region.X + 1)
		y := int32(region.Y + 1)
		x2 := int32(region.X + region.Dx - 1)
		y2 := int32(region.Y + region.Dy - 1)

		gl.Vertex2i(x, y)
		gl.Vertex2i(x, y2)

		gl.Vertex2i(x, y2)
		gl.Vertex2i(x2, y2)

		gl.Vertex2i(x2, y2)
		gl.Vertex2i(x2, y)

		gl.Vertex2i(x2, y)
		gl.Vertex2i(x, y)
		gl.End()
	}
}

func (c *iconWithText) Think(dt int64) {
}

func pickFromN(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "PickFromN", LuaInteger, LuaInteger, LuaTable) {
			return 0
		}
		min := L.ToInteger(-3)
		max := L.ToInteger(-2)
		var options []hui.Option
		var option_names []string
		L.PushNil()
		for L.Next(-2) != 0 {
			name := L.ToString(-2)
			option_names = append(option_names, name)
			path := L.ToString(-1)
			if !filepath.IsAbs(path) {
				path = filepath.Join(base.GetDataDir(), path)
			}
			option := iconWithText{
				Name: name,
				Icon: texture.Object{Path: base.Path(path)},
			}
			options = append(options, &option)
			L.Pop(1)
		}
		var selector hui.Selector
		if min == 1 && max == 1 {
			selector = hui.SelectExactlyOne
		} else {
			selector = hui.SelectInRange(min, max)
		}
		var chooser *hui.RosterChooser
		done := make(chan struct{})
		on_complete := func(m map[int]bool) {
			gp.RemoveChild(chooser)
			L.NewTable()
			count := 0
			for i := range options {
				if m[i] {
					count++
					L.PushInteger(int64(count))
					L.PushString(option_names[i])
					L.SetTable(-3)
				}
			}
			done <- struct{}{}
		}
		chooser = hui.MakeRosterChooser(options, selector, on_complete, nil)
		gp.script.syncStart()
		gp.AddChild(chooser, gui.Anchor{Wx: 0.5, Wy: 0.5, Bx: 0.5, By: 0.5})
		gp.script.syncEnd()
		<-done
		return 1
	}
}

func setGear(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SetGear", LuaEntity, LuaString) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		gear_name := L.ToString(-1)
		ent := LuaToEntity(L, gp.game, -2)
		if ent == nil {
			base.Error().Printf("Called SetGear on an invalid entity.")
			return 0
		}
		L.PushBoolean(ent.SetGear(gear_name))
		return 1
	}
}

// bindAi(target, source)
// bindAi("denizen", "denizen.lua")
// bindAi("intruder", "intruder.lua")
// bindAi("minions", "minions.lua")
// bindAi(ent, "fudgecake.lua")
// special sources: "human", "inactive", and in the future: "net"
// special targets: "denizen", "intruder", "minions", or an entity table
func bindAi(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "BindAi", LuaAnything, LuaString) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		source := L.ToString(-1)
		if L.IsTable(-2) {
			L.PushString("id")
			L.GetTable(-3)
			target := EntityId(L.ToInteger(-1))
			L.Pop(1)
			ent := gp.game.EntityById(target)
			if ent == nil {
				base.Error().Printf("Referenced an entity with id == %d which doesn't exist.", target)
				return 0
			}
			path := filepath.Join(base.GetDataDir(), "ais", filepath.FromSlash(L.ToString(-1)))
			if _, err := os.Stat(path); err != nil {
				base.Warn().Printf("No ai for %s: %v", ent.Name, err)
				path = ""
			}
			ent.Ai_file_override = base.Path(path)
			ent.LoadAi()
			return 0
		}
		target := L.ToString(-2)
		switch target {
		case "denizen":
			switch source {
			case "human":
				gp.game.Ai.denizens = inactiveAi{}
			case "net":
				base.Error().Printf("bindAi('denizen', 'net') is not implemented.")
				return 0
			default:
				gp.game.Ai.denizens = nil
				path := filepath.Join(base.GetDataDir(), "ais", source)
				gp.game.Ai.Path.Denizens = base.Path(path)
				ai_maker(path, gp.game, nil, &gp.game.Ai.denizens, DenizensAi)
				if gp.game.Ai.denizens == nil {
					gp.game.Ai.denizens = inactiveAi{}
				}
			}
		case "intruder":
			switch source {
			case "human":
				gp.game.Ai.intruders = inactiveAi{}
			case "net":
				base.Error().Printf("bindAi('intruder', 'net') is not implemented.")
				return 0
			default:
				gp.game.Ai.intruders = nil
				path := filepath.Join(base.GetDataDir(), "ais", source)
				gp.game.Ai.Path.Intruders = base.Path(path)
				ai_maker(path, gp.game, nil, &gp.game.Ai.intruders, IntrudersAi)
				if gp.game.Ai.intruders == nil {
					gp.game.Ai.intruders = inactiveAi{}
				}
			}
		case "minions":
			gp.game.Ai.minions = nil
			path := filepath.Join(base.GetDataDir(), "ais", source)
			gp.game.Ai.Path.Minions = base.Path(path)
			ai_maker(path, gp.game, nil, &gp.game.Ai.minions, MinionsAi)
			if gp.game.Ai.minions == nil {
				gp.game.Ai.minions = inactiveAi{}
			}
		default:
			base.Error().Printf("Specified unknown Ai target '%s'", target)
			return 0
		}

		return 0
	}
}

func setVisibility(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SetVisibility", LuaString) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		side_str := L.ToString(-1)
		var side Side
		switch side_str {
		case "denizens":
			side = SideHaunt
		case "intruders":
			side = SideExplorers
		default:
			base.Error().Printf("Cannot pass '%s' as first parameter of setVisibility()", side_str)
			return 0
		}
		base.Log().Printf("SetVisibility: %s", side_str)
		gp.game.SetVisibility(side)
		return 0
	}
}

func endPlayerInteraction(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "EndPlayerInteraction") {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		gp.game.player_inactive = true
		return 0
	}
}

func saveStore(gp *GamePanel, player *Player) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SaveStore") {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		UpdatePlayer(player, gp.script.L)
		str, err := base.ToGobToBase64(gp.game)
		if err != nil {
			base.Error().Printf("Error gobbing game state: %v", err)
			return 0
		}
		player.Game_state = str
		player.Name = "autosave"
		err = SavePlayer(player)
		if err != nil {
			base.Warn().Printf("Unable to save player: %v", err)
		}
		return 0
	}
}

func getLos(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "GetLos", LuaEntity) {
			return 0
		}
		ent := LuaToEntity(L, gp.game, -1)
		if ent == nil {
			base.Error().Printf("Tried to GetLos on an invalid entity.")
			return 0
		}
		if ent.los == nil || ent.los.grid == nil {
			base.Error().Printf("Tried to GetLos on an entity without vision.")
			return 0
		}
		L.NewTable()
		count := 0
		for x := range ent.los.grid {
			for y := range ent.los.grid[x] {
				if ent.los.grid[x][y] {
					count++
					L.PushInteger(int64(count))
					LuaPushPoint(L, x, y)
					L.SetTable(-3)
				}
			}
		}
		return 1
	}
}

func setVisibleSpawnPoints(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SetVisibleSpawnPoints", LuaString, LuaString) {
			return 0
		}
		switch L.ToString(-2) {
		case "denizens":
			gp.game.Los_spawns.Denizens.Pattern = L.ToString(-1)
		case "intruders":
			gp.game.Los_spawns.Intruders.Pattern = L.ToString(-1)
		default:
			base.Error().Printf("First parameter to SetVisibleSpawnPoints must be either 'denizens' or 'intruders'.")
			return 0
		}
		return 1
	}
}

func setCondition(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SetCondition", LuaEntity, LuaString, LuaBoolean) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		ent := LuaToEntity(L, gp.game, -3)
		if ent == nil {
			base.Warn().Printf("Tried to SetCondition on an entity that doesn't exist.")
			return 0
		}
		if ent.Stats == nil {
			base.Warn().Printf("Tried to SetCondition on an entity that doesn't have stats.")
			return 0
		}
		name := L.ToString(-2)
		if L.ToBoolean(-1) {
			ent.Stats.ApplyCondition(status.MakeCondition(name))
		} else {
			ent.Stats.RemoveCondition(name)
		}
		return 0
	}
}

func setPosition(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SetPosition", LuaEntity, LuaPoint) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		ent := LuaToEntity(L, gp.game, -2)
		if ent == nil {
			base.Warn().Printf("Tried to SetPosition on an entity that doesn't exist.")
			return 0
		}
		x, y := LuaToPoint(L, -1)
		ent.X = float64(x)
		ent.Y = float64(y)
		return 0
	}
}

func setHp(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SetHp", LuaEntity, LuaInteger) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		ent := LuaToEntity(L, gp.game, -2)
		if ent == nil {
			base.Warn().Printf("Tried to SetHp on an entity that doesn't exist.")
			return 0
		}
		if ent.Stats == nil {
			base.Warn().Printf("Tried to SetHp on an entity that doesn't have stats.")
			return 0
		}
		ent.Stats.SetHp(L.ToInteger(-1))
		return 0
	}
}

func setAp(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SetAp", LuaEntity, LuaInteger) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		ent := LuaToEntity(L, gp.game, -2)
		if ent == nil {
			base.Warn().Printf("Tried to SetAp on an entity that doesn't exist.")
			return 0
		}
		if ent.Stats == nil {
			base.Warn().Printf("Tried to SetAp on an entity that doesn't have stats.")
			return 0
		}
		ent.Stats.SetAp(L.ToInteger(-1))
		return 0
	}
}

func removeEnt(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "RemoveEnt", LuaEntity) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		ent := LuaToEntity(L, gp.game, -1)
		if ent == nil {
			base.Warn().Printf("Tried to RemoveEnt on an entity that doesn't exist.")
			return 0
		}
		removed := false
		for i := range gp.game.Ents {
			if gp.game.Ents[i] == ent {
				gp.game.Ents[i] = gp.game.Ents[len(gp.game.Ents)-1]
				gp.game.Ents = gp.game.Ents[0 : len(gp.game.Ents)-1]
				gp.game.viewer.RemoveDrawable(ent)
				removed = true
				break
			}
		}
		if !removed {
			base.Warn().Printf("Tried to RemoveEnt an entity that wasn't in the game.")
		}
		return 0
	}
}

func playAnimations(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "PlayAnimations", LuaEntity, LuaArray) {
			return 0
		}
		gp.script.syncStart()
		ent := LuaToEntity(L, gp.game, -2)
		gp.script.syncEnd()
		if ent == nil {
			base.Warn().Printf("Tried to PlayAnimation on an entity that doesn't exist.")
			return 0
		}
		ent.Sprite().Wait([]string{"ready", "killed"})
		if ent.Sprite().AnimState() == "ready" {
			L.PushNil()
			for L.Next(-2) != 0 {
				ent.Sprite().Command(L.ToString(-1))
				L.Pop(1)
			}
			ent.Sprite().Wait([]string{"ready", "killed"})
		}
		return 0
	}
}

func playMusic(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "PlayMusic", LuaString) {
			return 0
		}
		sound.PlayMusic(L.ToString(-1))
		return 0
	}
}

func stopMusic(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "StopMusic", LuaString) {
			return 0
		}
		sound.StopMusic()
		return 0
	}
}

func setMusicParam(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SetMusicParam", LuaString, LuaFloat) {
			return 0
		}
		sound.SetMusicParam(L.ToString(-2), L.ToNumber(-1))
		return 0
	}
}

func playSound(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "PlaySound", LuaString) {
			return 0
		}
		sound.PlaySound(L.ToString(-1), 1.0)
		return 0
	}
}

func removeWaypoint(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "RemoveWaypoint", LuaString) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		hit := false
		name := L.ToString(-1)
		for i := 0; i < len(gp.game.Waypoints); i++ {
			if gp.game.Waypoints[i].Name == name {
				hit = true
				gp.game.viewer.RemoveFloorDrawable(&gp.game.Waypoints[i])
				l := len(gp.game.Waypoints)
				gp.game.Waypoints[i] = gp.game.Waypoints[l-1]
				gp.game.Waypoints = gp.game.Waypoints[0 : l-1]
			}
		}
		if !hit {
			base.Error().Printf("RemoveWaypoint on waypoint '%s' which doesn't exist.", name)
			return 0
		}
		return 0
	}
}

func setWaypoint(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SetWaypoint", LuaString, LuaString, LuaPoint, LuaFloat) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()

		var wp waypoint
		side_str := L.ToString(-3)
		switch side_str {
		case "intruders":
			wp.Side = SideExplorers
		case "denizens":
			wp.Side = SideHaunt
		default:
			base.Error().Printf("Specified '%s' for the side parameter in SetWaypoint, must be 'intruders' or 'denizens'.", side_str)
			return 0
		}
		wp.Name = L.ToString(-4)
		// Remove any existing waypoint by the same name
		algorithm.Choose(&gp.game.Waypoints, func(w waypoint) bool {
			return w.Name != wp.Name
		})
		px, py := LuaToPoint(L, -2)
		wp.X = float64(px)
		wp.Y = float64(py)
		wp.Radius = L.ToNumber(-1)
		gp.game.Waypoints = append(gp.game.Waypoints, wp)
		return 0
	}
}

func setLosMode(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "SetLosMode", LuaString, LuaAnything) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		side_str := L.ToString(-2)
		var mode_str string
		if L.IsString(-1) {
			mode_str = L.ToString(-1)
		} else {
			mode_str = "rooms"
		}
		var side Side
		switch side_str {
		case "denizens":
			side = SideHaunt
		case "intruders":
			side = SideExplorers
		default:
			base.Error().Printf("Cannot pass '%s' as first parameters of setLosMode()", side_str)
			return 0
		}
		switch mode_str {
		case "none":
			gp.game.SetLosMode(side, LosModeNone, nil)
		case "blind":
			gp.game.SetLosMode(side, LosModeBlind, nil)
		case "all":
			gp.game.SetLosMode(side, LosModeAll, nil)
		case "entities":
			gp.game.SetLosMode(side, LosModeEntities, nil)
		case "rooms":
			if !L.IsTable(-1) {
				base.Error().Printf("The last parameter to setLosMode should be an array of rooms if mode == 'rooms'")
				return 0
			}
			L.PushNil()
			all_rooms := gp.game.House.Floors[0].Rooms
			var rooms []*house.Room
			for L.Next(-2) != 0 {
				index := L.ToInteger(-1)
				if index < 0 || index > len(all_rooms) {
					base.Error().Printf("Tried to reference room #%d which doesn't exist.", index)
					continue
				}
				rooms = append(rooms, all_rooms[index])
				L.Pop(1)
			}
			gp.game.SetLosMode(side, LosModeRooms, rooms)

		default:
			base.Error().Printf("Unknown los mode '%s'", mode_str)
			return 0
		}
		return 0
	}
}

func randFunc(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "Rand", LuaInteger) {
			return 0
		}
		n := L.ToInteger(-1)
		L.PushInteger(int64(gp.game.RandN(n) + 1))
		return 1
	}
}

func sleepFunc(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "Sleep", LuaFloat) {
			return 0
		}
		if gp.game.net.key != "" && replaying(L) {
			return 0 // the replay waits for every action already
		}
		seconds := L.ToNumber(-1)
		time.Sleep(time.Microsecond * time.Duration(1000000*seconds))
		return 1
	}
}

func endGameFunc(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "EndGame") {
			return 0
		}
		if key := gp.game.net.key; key != "" {
			// Agree that the other player's last turn ended the game, so that leaving
			// it now doesn't count as giving up. If ours ended it, GameOver already
			// said so.
			var net_id mrgnet.NetId
			fmt.Sscanf(base.GetStoreVal("netid"), "%d", &net_id)
			var resp mrgnet.UpdateGameResponse
			err := mrgnet.DoAction("update", mrgnet.UpdateGameRequest{Id: net_id, Game_key: key, Over: true}, &resp)
			if err != nil {
				base.Error().Printf("Unable to tell the server that the game is over: %v", err)
			}
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		gp.game.Ents = nil
		gp.game.Think(1) // This should clean things up
		Restart(gp.menuAfter())
		// Nothing is left that the rest of the script could work with.
		base.Log().Printf("The game is over, stopping its script.")
		LuaSetExecutionLimit(L, 1)
		return 0
	}
}

func netSideFunc(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "Side") {
			return 0
		}
		if gp.game.net.game == nil {
			// If we haven't gotten the game yet that is because it is the first
			// turn, so it must be the Denizens turn.
			L.PushString("Denizens")
			return 1
		}
		var net_id mrgnet.NetId
		fmt.Sscanf(base.GetStoreVal("netid"), "%d", &net_id)
		switch {
		case gp.game.net.game.Denizens_id == net_id:
			L.PushString("Denizens")
		case gp.game.net.game.Intruders_id == net_id:
			L.PushString("Intruders")
		default:
			base.Error().Printf("Asked for a net side, but don't know the side.")
			L.PushString("Unknown")
		}
		return 1
	}
}

func updateStateFunc(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "UpdateState", LuaString) {
			return 0
		}
		if gp.game.net.key == "" {
			base.Error().Printf("Tried to UpdateState in a non-Net game.")
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		var net_id mrgnet.NetId
		fmt.Sscanf(base.GetStoreVal("netid"), "%d", &net_id)
		var req mrgnet.UpdateGameRequest
		req.Id = net_id
		req.Game_key = gp.game.net.key
		req.Round = (gp.game.Turn+1)/2 - 1 // Server is base-0, lua is base-1
		req.Intruders = gp.game.Side == SideExplorers
		req.Before = []byte(L.ToString(-1))
		var resp mrgnet.UpdateGameResponse
		if err := mrgnet.DoAction("update", req, &resp); err != nil {
			base.Error().Printf("Error updating game state: %v", err)
			return 0
		}
		gp.game.net.seed = resp.Seed
		gp.game.net.actions = 0
		base.Log().Printf("UpdateState: Turn = %d, Side = %d", gp.game.Turn, gp.game.Side)
		return 0
	}
}

func updateExecsFunc(gp *GamePanel, name string, over bool) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, name, LuaString, LuaArray) {
			return 0
		}
		if gp.game.net.key == "" {
			base.Error().Printf("Tried to UpdateExecs in a non-Net game.")
			return 0
		}
		buf := bytes.NewBuffer(nil)
		err := LuaEncodeValue(buf, L, -1)
		if err != nil {
			base.Error().Printf("Unable to serialize execs: %v", err)
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		var net_id mrgnet.NetId
		fmt.Sscanf(base.GetStoreVal("netid"), "%d", &net_id)
		var req mrgnet.UpdateGameRequest
		req.Id = net_id
		req.Game_key = gp.game.net.key
		req.Round = (gp.game.Turn+1)/2 - 1 // Server is base-0, lua is base-1
		req.Intruders = gp.game.Side == SideExplorers
		req.Execs = buf.Bytes()
		req.After = []byte(L.ToString(-2))
		req.Over = over
		var resp mrgnet.UpdateGameResponse
		if err := mrgnet.DoAction("update", req, &resp); err != nil {
			base.Error().Printf("Error updating game execs: %v", err)
			return 0
		}
		base.Log().Printf("Successfully update game execs: %v", gp.game.net.key)
		return 0
	}
}

// netWaitFunc waits for the other player's turn, and returns false if they
// gave up instead.
func netWaitFunc(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "Wait") {
			return 0
		}
		if gp.game.net.key == "" {
			base.Error().Printf("Tried to Wait in a non-net game.")
			return 0
		}
		var net_id mrgnet.NetId
		fmt.Sscanf(base.GetStoreVal("netid"), "%d", &net_id)
		var req mrgnet.StatusRequest
		req.Game_key = gp.game.net.key
		req.Id = net_id
		req.Sizes_only = true
		for {
			var resp mrgnet.StatusResponse
			expect := gp.game.Turn + 1
			// The script relies on the other turn being there once this returns, so
			// keep trying even if the server can't be reached.
			if err := mrgnet.DoAction("status", req, &resp); err != nil {
				base.Error().Printf("Unable to check for the other player's turn: %v", err)
			} else if resp.Game.Winner != 0 {
				base.Log().Printf("The other player gave up")
				L.PushBoolean(false)
				return 1
			} else if len(resp.Game.Before) == expect && len(resp.Game.Execs) == expect {
				base.Log().Printf("Found the expected %d states", expect)
				break
			} else {
				base.Log().Printf("Found %d instead of %d states", len(resp.Game.Execs), expect)
			}
			time.Sleep(time.Second * 5)
		}
		L.PushBoolean(true)
		return 1
	}
}

func netLatestStateAndExecsFunc(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		if !LuaCheckParamsOk(L, "LatestStateAndExecs") {
			return 0
		}
		if gp.game.net.key == "" {
			base.Error().Printf("Tried to get LatestStateAndExecs in a non-net game.")
			return 0
		}
		var net_id mrgnet.NetId
		fmt.Sscanf(base.GetStoreVal("netid"), "%d", &net_id)
		var req mrgnet.StatusRequest
		req.Game_key = gp.game.net.key
		req.Id = net_id
		var resp mrgnet.StatusResponse
		if err := mrgnet.DoAction("status", req, &resp); err != nil {
			base.Error().Printf("Unable to get the latest turn: %v", err)
			return 0
		}
		g := resp.Game
		if len(g.Before) == 0 || len(g.Before) != len(g.Execs) || len(g.After) != len(g.Execs) {
			base.Error().Printf("Not the same number of States and Execs")
			return 0
		}
		last := len(g.Execs) - 1
		// This is called at the end of our turn, before anything happens to the
		// state that we sent.
		before, err := peekState(string(g.Before[last]))
		rules := turnStartRules(gp)
		spawns := levelSpawns(gp, before)
		gp.script.syncStart()
		defer gp.script.syncEnd()
		gp.game.net.seeds = g.Seeds
		if last < len(g.Seeds) {
			gp.game.net.seed = g.Seeds[last]
		} else {
			base.Error().Printf("The server didn't pick the dice for turn %d", last)
		}
		gp.game.net.actions = 0

		if err != nil {
			gp.game.net.problems = []string{fmt.Sprintf("can't read the start of the turn: %v", err)}
			before = &gameDataGobbable{}
		} else {
			gp.game.net.problems = checkTurnStart(gp.game.Ents, before, turnStartLevel{
				rule: func(ent *Entity) turnStartRule { return rules[ent.Id] },
				def:  entityBase,
				spawn: func(ent *Entity) (turnStartRule, bool) {
					rule, ok := spawns[ent.Id]
					return rule, ok || gp.game.inSpawnPoint(ent)
				},
				next: gp.game.Entity_id,
			})
		}
		gp.game.net.fixState, gp.game.net.fixEnts = "", nil
		if len(gp.game.net.problems) > 0 {
			gp.game.net.fixState, gp.game.net.fixEnts = string(g.Before[last]), living(before.Ents)
		}

		L.PushString(string(g.Before[last]))
		LuaDecodeValue(bytes.NewBuffer(g.Execs[last]), L, execEnts(gp.game, before, string(g.After[last])))
		L.PushString(string(g.After[last]))
		return 3
	}
}

// turnStartRules asks the level script what it does to each entity when its
// side's turn starts, beyond what always happens. Levels that do more have a
// TurnStart(ent) that returns {Ap = the most Ap it gets, Moves = true if the
// level can move it}, or nil.
func turnStartRules(gp *GamePanel) map[EntityId]turnStartRule {
	L := gp.script.L
	rules := make(map[EntityId]turnStartRule)
	L.GetGlobal("TurnStart")
	defined := L.IsFunction(-1)
	L.Pop(1)
	if !defined {
		return rules
	}
	// The script's own functions sync, so it can't be held while it runs.
	gp.script.syncStart()
	ents := slices.Clone(gp.game.Ents)
	gp.script.syncEnd()
	for _, ent := range ents {
		L.GetGlobal("TurnStart")
		gp.script.syncStart()
		LuaPushEntity(L, ent)
		gp.script.syncEnd()
		if err := L.Call(1, 1); err != nil {
			L.Pop(1)
			base.Error().Printf("TurnStart: %v", err)
			return rules
		}
		if L.IsTable(-1) {
			var rule turnStartRule
			L.GetField(-1, "Ap")
			rule.Ap = L.ToInteger(-1)
			L.GetField(-2, "Moves")
			rule.Moves = L.ToBoolean(-1)
			L.Pop(2)
			rules[ent.Id] = rule
		}
		L.Pop(1)
	}
	return rules
}

// levelSpawns asks the level script about each entity that's new in before,
// if it can spawn it where it is when a turn starts, beyond in a spawn point.
// Levels that can have a TurnStartSpawn(name, pos) that says so, with true
// or a rule like TurnStart's for what it does to it then.
func levelSpawns(gp *GamePanel, before *gameDataGobbable) map[EntityId]turnStartRule {
	L := gp.script.L
	spawns := make(map[EntityId]turnStartRule)
	L.GetGlobal("TurnStartSpawn")
	defined := L.IsFunction(-1)
	L.Pop(1)
	if !defined || before == nil {
		return spawns
	}
	known := make(map[EntityId]bool)
	gp.script.syncStart()
	for _, ent := range gp.game.Ents {
		known[ent.Id] = true
	}
	gp.script.syncEnd()
	for _, ent := range before.Ents {
		if known[ent.Id] {
			continue
		}
		L.GetGlobal("TurnStartSpawn")
		L.PushString(ent.Defname)
		x, y := ent.Pos()
		LuaPushPoint(L, x, y)
		if err := L.Call(2, 1); err != nil {
			L.Pop(1)
			base.Error().Printf("TurnStartSpawn: %v", err)
			return spawns
		}
		if L.IsTable(-1) {
			L.GetField(-1, "Ap")
			spawns[ent.Id] = turnStartRule{Ap: L.ToInteger(-1)}
			L.Pop(1)
		} else if L.ToBoolean(-1) {
			spawns[ent.Id] = turnStartRule{}
		}
		L.Pop(1)
	}
	return spawns
}

// netReplayFunc runs the function that replays the other player's turn, and
// returns whether it got through it. Whatever they sent shouldn't keep their
// turn from being checked, and Lua doesn't have pcall here.
func netReplayFunc(L *lua.State) int {
	if L.GetTop() != 1 || !L.IsFunction(1) {
		base.Error().Printf("Net.Replay takes a function")
		return 0
	}
	L.SetGlobal("__replay")
	err := LuaDoString(L, "__replay()")
	L.PushNil()
	L.SetGlobal("__replay")
	if err != nil {
		base.Error().Printf("Replaying the other player's turn failed: %v", err)
	}
	// A Go function that failed the replay left the limit at nothing.
	LuaSetExecutionLimit(L, 250000)
	L.PushBoolean(err == nil)
	return 1
}

// netCheckTurnFunc compares how the replay of the other player's turn ended
// with the state that they sent, and returns whether the whole turn checked
// out. The second argument can list keys of the store that aren't compared.
func netCheckTurnFunc(gp *GamePanel) lua.LuaGoFunction {
	return func(L *lua.State) int {
		// The level can say which keys of its store only matter to one player,
		// like what they were told already.
		skip := []string{"execs", "game"}
		if L.GetTop() == 2 {
			if !LuaCheckParamsOk(L, "CheckTurn", LuaString, LuaTable) {
				return 0
			}
			for i := 1; i <= int(L.ObjLen(2)); i++ {
				L.RawGeti(2, i)
				skip = append(skip, L.ToString(-1))
				L.Pop(1)
			}
			L.Pop(1)
		} else if !LuaCheckParamsOk(L, "CheckTurn", LuaString) {
			return 0
		}
		gp.script.syncStart()
		defer gp.script.syncEnd()
		state := L.ToString(1)
		problems := gp.game.net.problems
		gp.game.net.problems = nil
		after, err := peekState(state)
		if err != nil {
			problems = append(problems, fmt.Sprintf("can't read the end of the turn: %v", err))
		} else {
			problems = append(problems, checkTurnEnd(gp.game.Ents, after)...)
			ts, _ := splitState(state)
			ours := bytes.NewBuffer(nil)
			L.GetGlobal("store")
			LuaEncodeValue(ours, L, -1)
			L.Pop(1)
			// Not what the turn did or the state it started in either.
			problems = append(problems, checkStore(ours.Bytes(), ts.Store, func(id EntityId) bool { return gp.game.EntityById(id) != nil }, skip...)...)
		}
		for _, problem := range problems {
			base.Warn().Printf("The other player's turn doesn't check out: %s", problem)
		}
		L.PushBoolean(len(problems) == 0)
		return 1
	}
}

// Ripped from game/ai/ai.go - should probably sync up with it
func registerUtilityFunctions(L *lua.State) {
	L.Register("print", func(L *lua.State) int {
		var res string
		n := L.GetTop()
		for i := -n; i < 0; i++ {
			res += LuaStringifyParam(L, i) + " "
		}
		base.Log().Printf("GameScript(%p): %s", L, res)
		return 0
	})
}
