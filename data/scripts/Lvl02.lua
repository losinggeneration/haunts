-- The Golem wakes beneath the Bosch Estate.
--
-- One rift is open at a time, and both sides have a waypoint on it.  If the
-- Golem is still within RiftRange of it when its turn starts it draws from
-- it, and shades come through around it.  After Draws of them the Denizens
-- win.  An Intruder that gets within RiftRange first, or while the Golem
-- waits there, turns the rift on the Golem instead, for Feedback damage.
-- Either way that rift closes for good and another one opens.  The
-- Intruders win when the Golem is destroyed, the Denizens if every Intruder
-- dies.

RiftRange = 3
Draws = 3
Feedback = 20
Shades = 3
MasterName = "Golem"
ServitorEnts = {
  {"Angry Shade", 1},
  {"Lost Soul", 1},
  {"Vengeful Wraith", 2},
}

function setLosModeToRoomsWithSpawnsMatching(side, pattern)
  sp = Script.GetSpawnPointsMatching(pattern)
  rooms = {}
  for i, spawn in pairs(sp) do
    rooms[i] = Script.RoomAtPos(spawn.Pos)
  end
  Script.SetLosMode(side, rooms)
end

function Side()
  if Net.Active() then
    return Net.Side()
  end
  return store.side
end

-- Rules only run for the player whose turn it is, so in pass and play this
-- is whoever is at the keyboard.  Against the computer the player only hears
-- about their own side.
function Tell(side, dialog, args)
  if Side() ~= "Humans" and Side() ~= side then
    return
  end
  if args then
    Script.DialogBox(dialog, args)
  else
    Script.DialogBox(dialog)
  end
end

function OnStartup()
  if Net.Active() and CheckGameOver() then
    return
  end
  Script.PlayMusic("Haunts/Music/Adaptive/Bed 1")
  if not store.tension then
    store.tension = 0.0
  end
  Script.SetMusicParam("tension_level", store.tension)
  if Net.Active() then
    Script.SetVisibility(string.lower(Side()))
  end
end

function Init(data)
  if Net.Active() then
    -- Only the player starting the game runs Init(), and they're the Denizens.
    side_choices = {"Denizens"}
  else
    side_choices = Script.ChooserFromFile("ui/start/versus/side.json")
  end

  Script.LoadHouse("Lvl_02_Basement_Lab")
  Script.PlayMusic("Haunts/Music/Adaptive/Bed 1")
  Tension(0.1)

  store.side = side_choices[1]
  if store.side == "Humans" or Net.Active() then
    Script.BindAi("denizen", "human")
    Script.BindAi("minions", "minions.lua")
    Script.BindAi("intruder", "human")
  elseif store.side == "Denizens" then
    Script.BindAi("denizen", "human")
    Script.BindAi("minions", "minions.lua")
    Script.BindAi("intruder", "intruders.lua")
  elseif store.side == "Intruders" then
    Script.BindAi("denizen", "denizens.lua")
    Script.BindAi("minions", "minions.lua")
    Script.BindAi("intruder", "human")
  end

  store.Rifts = {}
  for _, spawn in pairs(Script.GetSpawnPointsMatching("Relic_Spawn")) do
    table.insert(store.Rifts, Script.SpawnEntityAtPosition("Rift", spawn.Pos))
  end
  store.draws = 0
  store.disruptions = 0
  store.toldDraws = 0
  store.toldDisruptions = 0

  local intruder_spawn = Script.GetSpawnPointsMatching("Intruders_Start")
  for _, name in pairs({"Collector", "Occultist", "Reporter"}) do
    Script.SpawnEntitySomewhereInSpawnPoints(name, intruder_spawn, false)
  end

  store.execs = {}
  Tell("Denizens", "ui/dialog/Lvl02/Lvl_02_Opening_Denizens.json")
  Script.FocusPos(Script.GetSpawnPointsMatching("Master_Start")[1].Pos)
  Script.SetVisibility("denizens")
  Script.SpawnEntitySomewhereInSpawnPoints(MasterName, Script.GetSpawnPointsMatching("Master_.*"), false)
  BindAis()
  setLosModeToRoomsWithSpawnsMatching("denizens", "Servitors_.*")
  Script.PlaceEntities("Servitors_.*", ServitorEnts, 0, 8)
  OpenRift()
  store.execs = {}
end

-- When the computer plays the Golem or the Intruders they make for the
-- rift.  The servitors have ais of their own.
function BindAis()
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Name == MasterName then
      Script.BindAi(ent, "ch02/golem.lua")
    elseif ent.Side.Intruder then
      Script.BindAi(ent, "ch02/rift.lua")
    end
  end
end

function Tension(t)
  store.tension = t
  Script.SetMusicParam("tension_level", t)
end

function RoundStart(intruders, round)
  turn_started = false
  if store.execs == nil then
    store.execs = {}
  end
  side = {Intruder = intruders, Denizen = not intruders, Npc = false, Object = false}

  Script.SetLosMode("intruders", "entities")
  Script.SetLosMode("denizens", "entities")

  if CheckWin() then
    return
  end

  -- Online the other side's RoundEnd doesn't run here, so get this turn ready
  -- now.
  if Net.Active() then
    if Side() == "Denizens" then
      denizensOnRound()
    else
      intrudersOnRound()
    end
  end

  -- The Golem waited out the Intruders' turn at the rift.
  if not intruders and AtRift(MasterEnt()) and (not Net.Active() or Side() == "Denizens") then
    Draw(MasterEnt())
    if store.victory then
      return
    end
  end

  SelectCharAtTurnStart(side)
  if Side() == "Humans" then
    Script.SetVisibility(intruders and "intruders" or "denizens")
    Script.ShowMainBar(true)
  else
    -- Against the computer the player only ever sees through their own
    -- side's eyes, whatever the computer's setup switched to.
    Script.SetVisibility(string.lower(Side()))
    Script.ShowMainBar(intruders == (Side() == "Intruders"))
  end
  SendTurnStart()
end

-- The turn as it starts, which is what the other player replays it from.
-- Online it goes to the server.
function SendTurnStart()
  -- What happened before this is part of the state.
  store.execs = {}
  store.game = nil  --otherwise every state contains all of the ones before it.
  store.game = Script.SaveGameState()
  if Net.Active() then
    Net.UpdateState(store.game)
  end
  turn_started = true
end

function SelectCharAtTurnStart(side)
  local ent = GetEntityWithMostAP(side)
  if ent then
    Script.SelectEnt(ent)
  end
end

function GetEntityWithMostAP(side)
  entToSelect = nil
  for _, ent in pairs(Script.GetAllEnts()) do
    if (ent.Side.Intruder and side.Intruder) or (ent.Side.Denizen and side.Denizen) then
      if not entToSelect or entToSelect.ApCur < ent.ApCur then
        entToSelect = ent
      end
    end
  end
  return entToSelect
end

function OnMove(ent, path)
  return table.getn(path)
end

function OnAction(intruders, round, exec)
  if store.execs == nil then
    store.execs = {}
  end
  store.execs[table.getn(store.execs) + 1] = exec
  if store.victory or not exec.Ent then
    return
  end

  local ent = exec.Ent
  if ent.Side.Intruder and AtRift(ent) then
    Disrupt()
  end

  if CheckWin() then
    return
  end

  --after any action, if this ent's Ap is 0, we can select the next ent for them
  if ent.ApCur == 0 then
    local nextEnt = GetEntityWithMostAP(ent.Side)
    if nextEnt and nextEnt.ApCur > 0 then
      if exec.Action.Type ~= "Move" then
        Script.Sleep(2)
      end
      Script.SelectEnt(nextEnt)
    end
  end
end

function AtRift(ent)
  return store.Rift and ent and ent.Pos and ent.HpCur > 0 and Distance(ent.Pos, store.Rift.Pos) <= RiftRange
end

-- The Golem draws from the open rift, and shades come through around it.
function Draw(golem)
  store.draws = store.draws + 1
  if store.draws >= Draws then
    Script.Sleep(2)
    GameOver("ui/dialog/Lvl02/Lvl_02_Victory_Denizens.json")
    return
  end
  Tension(0.3 + 0.2 * store.draws)
  local near = {}
  for _, p in pairs(Script.GetLos(golem)) do
    if Distance(p, golem.Pos) <= 4 then
      table.insert(near, p)
    end
  end
  local n = 0
  while n < Shades and table.getn(near) > 0 do
    local p = table.remove(near, Script.Rand(table.getn(near)))
    local shade = StoreSpawn("Angry Shade", p)
    if shade then
      Script.SetAp(shade, 0)
      n = n + 1
    end
  end
  Tell("Denizens", "ui/dialog/Lvl02/Lvl_02_Golem_Reaches_Rift_Denizens.json", {left = Draws - store.draws})
  OpenRift()
end

-- An Intruder turns the open rift on the Golem.
function Disrupt()
  store.disruptions = store.disruptions + 1
  StoreDamage(Feedback, MasterEnt())
  if CheckWin() then
    return
  end
  Tension(0.6)
  Tell("Intruders", "ui/dialog/Lvl02/Lvl_02_Intruder_Reaches_Rift_Intruders.json", {hp = MasterEnt().HpCur})
  OpenRift()
end

-- Closes the open rift and opens one of the rest.  Once they're all closed
-- Online, what the other player's level spawned when their turn started has
-- to be something it could have: shades come through around the Golem.
function TurnStartSpawn(name, pos)
  local golem = MasterEnt()
  return name == "Angry Shade" and golem ~= nil and Distance(pos, golem.Pos) <= 4
end

-- it's a fight.
function OpenRift()
  if store.Rift then
    StoreRemove(store.Rift)
    for i, rift in pairs(store.Rifts) do
      if rift.id == store.Rift.id then
        table.remove(store.Rifts, i)
        break
      end
    end
  end
  local n = table.getn(store.Rifts)
  if n == 0 then
    store.Rift = nil
    StoreWaypoint("Rift", "", "", "", true)
    StoreWaypoint("RiftInt", "", "", "", true)
    return
  end
  store.Rift = store.Rifts[Script.Rand(n)]
  StoreWaypoint("Rift", "denizens", store.Rift.Pos, RiftRange, false)
  StoreWaypoint("RiftInt", "intruders", store.Rift.Pos, RiftRange, false)
end

-- The Intruders win when the Golem is destroyed, the Denizens when every
-- Intruder is dead.
function CheckWin()
  if store.victory then
    return true
  end
  local golem = MasterEnt()
  if not golem or golem.HpCur <= 0 then
    Script.Sleep(2)
    GameOver("ui/dialog/Lvl02/Lvl_02_Victory_Intruders.json")
    return true
  end
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Side.Intruder and ent.HpCur > 0 then
      return false
    end
  end
  Script.Sleep(2)
  GameOver("ui/dialog/Lvl02/Lvl_02_Victory_Denizens.json")
  return true
end

-- Shows who won and ends the game.  Online this turn gets sent right away,
-- since it won't end the normal way, and the other player finds out who won
-- when they replay it.  If this is that replay there's nothing to send.
function GameOver(dialog)
  -- One action can end the game more than one way, only the first counts.
  if store.victory then
    return
  end
  store.victory = dialog
  -- The replay ends first, then CheckGameOver() says who won.
  if replaying then
    return
  end
  if Net.Active() then
    if not turn_started then
      SendTurnStart()
    end
    Net.GameOver(Script.SaveGameState(), store.execs)
  end
  Script.DialogBox(dialog)
  Script.EndGame()
end

-- Ends the game here too if the other player already won.
function CheckGameOver()
  if store.victory then
    Script.DialogBox(store.victory)
    Script.EndGame()
    return true
  end
  return false
end

-- Shows the other side's turn: from the state it started in, do what they did.
function DoPlayback(state, execs, intruders)
  local kept_store = store
  Script.LoadGameState(state)
  if Net.Active() then
    -- Only their actions, the rules run again after each one and do the rest,
    -- so what the rules did comes from here and not from what was sent.
    local actions = {}
    for _, exec in ipairs(execs) do
      if exec.__encoded then
        table.insert(actions, exec)
      end
    end
    execs = actions
  else
    -- In pass and play the rules already ran, what changed since the start
    -- of the turn has to stay.
    store = kept_store
  end

  --focus the camera on somebody on each team.
  side2 = {Intruder = not intruders, Denizen = intruders, Npc = false, Object = false}  --reversed because it's still one side's turn when we're replaying their actions for the other side.
  ent2 = GetEntityWithMostAP(side2)
  if ent2 then  --they might not have anyone yet, or not anymore.
    Script.FocusPos(ent2.Pos)
  end

  for _, exec in pairs(execs) do
    if exec.script_spawn then
      doSpawn(exec)
    elseif exec.script_remove then
      doRemove(exec)
    elseif exec.script_damage then
      doDamage(exec)
    elseif exec.script_waypoint then
      doWaypoint(exec)
    else
      Script.DoExec(exec)
    end
  end
  BindAis()
end

function RoundEnd(intruders, round)
  if Net.Active() then
    Net.UpdateExecs(Script.SaveGameState(), store.execs)
    Script.ShowMainBar(false)
    if not Net.Wait() then
      Script.DialogBox("ui/dialog/gave_up.json")
      Script.EndGame()
      return
    end
    local state, execs, after = Net.LatestStateAndExecs()
    replaying = true
    -- Whatever they sent, the replay has to get as far as the check.
    local replayed = Net.Replay(function()
      DoPlayback(state, execs, intruders)
    end)
    replaying = false
    -- The turn ends the way it ended here, whatever they say.
    local checked = Net.CheckTurn(after)
    if not (replayed and checked) then
      Script.DialogBox("ui/dialog/turn_mismatch.json")
    end
    if CheckGameOver() then
      return
    end
    Script.ShowMainBar(true)
    return
  end

  if Side() == "Humans" then
    Script.ShowMainBar(false)
    Script.SetLosMode("intruders", "blind")
    Script.SetLosMode("denizens", "blind")
    if intruders then
      Script.SetVisibility("denizens")
      Script.DialogBox("ui/dialog/Lvl02/pass_to_denizens.json")
    else
      Script.SetVisibility("intruders")
      Script.DialogBox("ui/dialog/Lvl02/pass_to_intruders.json")
    end
    Script.SetLosMode("intruders", "entities")
    Script.SetLosMode("denizens", "entities")
    DoPlayback(store.game, store.execs, intruders)
  end

  if intruders then
    denizensOnRound()
  else
    intrudersOnRound()
  end
  store.execs = {}
end

-- What the Intruders hear at the start of their turn.
function intrudersOnRound()
  if not store.bIntruderIntroDone then
    store.bIntruderIntroDone = true
    Tell("Intruders", "ui/dialog/Lvl02/Lvl_02_Opening_Intruders.json")
    Tension(0.2)
  end
  if store.draws > store.toldDraws then
    store.toldDraws = store.draws
    Tell("Intruders", "ui/dialog/Lvl02/Lvl_02_Golem_Reaches_Rift_Intruders.json", {left = Draws - store.draws})
  end
  if AtRift(MasterEnt()) then
    Tell("Intruders", "ui/dialog/Lvl02/Lvl_02_Golem_At_Rift_Intruders.json")
  end
end

-- And the Denizens at the start of theirs.
function denizensOnRound()
  if store.disruptions > store.toldDisruptions then
    store.toldDisruptions = store.disruptions
    local golem = MasterEnt()
    if golem then
      Tell("Denizens", "ui/dialog/Lvl02/Lvl_02_Intruder_Reaches_Rift_Denizens.json", {hp = golem.HpCur})
    end
  end
end

function MasterEnt()
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Name == MasterName then
      return ent
    end
  end
end

function Distance(a, b)
  return math.abs(a.X - b.X) + math.abs(a.Y - b.Y)
end

-- Everything the rules do to the house goes in the turn's execs too, so the
-- other player sees it happen when they replay it.
function StoreSpawn(name, pos)
  local exec = {script_spawn=true, name=name, pos=pos}
  store.execs[table.getn(store.execs) + 1] = exec
  return doSpawn(exec)
end

function doSpawn(exec)
  return Script.SpawnEntityAtPosition(exec.name, exec.pos)
end

function StoreRemove(ent)
  local exec = {script_remove=true, entity=ent}
  store.execs[table.getn(store.execs) + 1] = exec
  doRemove(exec)
end

function doRemove(exec)
  if exec.entity then
    Script.RemoveEnt(exec.entity)
  end
end

function StoreDamage(amount, ent)
  local exec = {script_damage=true, entity=ent, hp=ent.HpCur - amount}
  store.execs[table.getn(store.execs) + 1] = exec
  doDamage(exec)
end

function doDamage(exec)
  Script.SetHp(exec.entity, exec.hp)
end

function StoreWaypoint(name, side, pos, radius, remove)
  local exec = {script_waypoint=true, name=name, side=side, pos=pos, radius=radius, remove=remove}
  store.execs[table.getn(store.execs) + 1] = exec
  doWaypoint(exec)
end

function doWaypoint(exec)
  if exec.remove then
    return Script.RemoveWaypoint(exec.name)
  end
  return Script.SetWaypoint(exec.name, exec.side, exec.pos, exec.radius)
end
