-- Lt. Sax escapes Tyree Sanitorium.
--
-- The Intruders start with the Ghost Hunter alone.  An Intruder that ends an
-- action within RescueRange of a patient frees them.  The first is always an
-- ally, after that each is an ally three times in five until there are three,
-- and otherwise one of the Infected, who joins the Denizens.  Coming within
-- RescueRange of the formula (the antidote under the Intruders' first
-- waypoint) picks it up and sounds the alarm.  The Intruders win when whoever
-- carries it reaches the way out.  The Denizens win if the carrier dies, or
-- every Intruder does.
--
-- Dr. Tyree sounds the alarm early by identifying an escapee.  Once it sounds,
-- orderlies come in at the start of every Intruders' turn.  Signal Shift
-- Change brings in fresh staff at the start of the Denizens' next turn.

RescueRange = 3
Allies = {"Collector", "Reporter", "Detective"}
MasterName = "Administrator"
ServitorEnts = {
  {"Attendant", 2},
  {"Technician", 3},
}

function setLosModeToRoomsWithSpawnsMatching(side, pattern)
  sp = Script.GetSpawnPointsMatching(pattern)
  rooms = {}
  for i, spawn in pairs(sp) do
    rooms[i] = Script.RoomAtPos(spawn.Pos)
  end
  Script.SetLosMode(side, rooms)
end

function IsStoryMode()
  return true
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
function Tell(side, dialog)
  if Side() == "Humans" or Side() == side then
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

  Script.LoadHouse("Lvl_03_Sanitorium")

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

  -- The first antidote is the formula, the rest are decoys.
  local relics = Script.GetSpawnPointsMatching("Relic_Spawn")
  store.Waypoint = Script.SpawnEntitySomewhereInSpawnPoints("Antidote", relics, false)
  Script.SetWaypoint("Waypoint1", "intruders", store.Waypoint.Pos, RescueRange)
  for i = 1, 3 do
    Script.SpawnEntitySomewhereInSpawnPoints("Antidote", relics, false)
  end

  local patients = Script.GetSpawnPointsMatching("Patient_Start")
  for i = 1, table.getn(patients) do
    local p = Script.SpawnEntitySomewhereInSpawnPoints("Patient", patients, false)
    if p then
      Script.SetWaypoint("Patient" .. p.id, "intruders", p.Pos, RescueRange)
    end
  end

  store.nIntrudersFound = 0
  store.nMonstersFound = 0
  store.bWaypointDown = false
  store.bFloodStarted = false
  store.bShiftChange = false
end

-- Units the computer plays use the level's ais.  Each is only bound once,
-- since one of them may be in the middle of its turn.
function BindAis()
  if not store.Bound then
    store.Bound = {}
  end
  for _, ent in pairs(Script.GetAllEnts()) do
    local ai = nil
    if ent.Side.Intruder then
      ai = "ch03/sax.lua"
    elseif ent.Name == MasterName then
      ai = "ch03/tyree.lua"
    elseif ent.Side.Denizen then
      ai = "ch03/staff.lua"
    end
    if ai and not store.Bound[ent.id] then
      store.Bound[ent.id] = true
      Script.BindAi(ent, ai)
    end
  end
end

function intrudersSetup()
  if not store.bDoneIntruderIntro then
    store.bDoneIntruderIntro = true
    Tell("Intruders", "ui/dialog/Lvl03/Lvl_03_Opening_Intruders.json")
  end
  local spawn = Script.GetSpawnPointsMatching("Intruder_Start1")
  Script.SpawnEntitySomewhereInSpawnPoints("Ghost Hunter", spawn, false)
  BindAis()
  Script.SaveStore()
end

function denizensSetup()
  Script.SetVisibility("denizens")
  Script.SpawnEntitySomewhereInSpawnPoints(MasterName, Script.GetSpawnPointsMatching("Master_.*"), false)
  setLosModeToRoomsWithSpawnsMatching("denizens", "Servitors_Start")
  Script.PlaceEntities("Servitors_Start", ServitorEnts, 0, 10)
  BindAis()
end

function RoundStart(intruders, round)
  turn_started = false
  if store.execs == nil then
    store.execs = {}
  end
  side = {Intruder = intruders, Denizen = not intruders, Npc = false, Object = false}

  Script.SetLosMode("intruders", "entities")
  Script.SetLosMode("denizens", "entities")

  if round == 1 then
    if intruders then
      intrudersSetup()
    else
      Script.FocusPos(Script.GetSpawnPointsMatching("Master_Start")[1].Pos)
      Tell("Denizens", "ui/dialog/Lvl03/Lvl_03_Opening_Denizens.json")
      denizensSetup()
    end
    if Side() ~= "Humans" then
      -- Against the computer the player only ever sees through their own
      -- side's eyes, whatever the computer's setup switched to.
      Script.SetVisibility(string.lower(Side()))
    end
    Script.EndPlayerInteraction()
    SendTurnStart()
    return
  end

  -- Poison can kill the carrier between turns.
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

  -- Once the alarm sounds, orderlies come in at the start of each Intruders'
  -- turn, out of the Intruders' sight.
  if store.bFloodStarted and intruders then
    local flood = Script.GetSpawnPointsMatching("Flood_Point")
    for i = 1, 3 do
      if TotalDeniCount() < 20 then
        local ent = Script.SpawnEntitySomewhereInSpawnPoints("Orderly", flood, true)
        if ent then
          Script.SetAp(ent, 0)
        end
      end
    end
    BindAis()
  end

  if store.bShiftChange and not intruders then
    store.bShiftChange = false
    local value = ValueForReinforce()
    if value > 1 then
      local spawns = Script.GetSpawnPointsMatching("Servitors_Start")
      for i = 1, math.floor(value / 2 + 0.5) do
        local name = ServitorEnts[2][1]
        if Script.Rand(4) > 2 then
          name = ServitorEnts[1][1]
        end
        Script.SpawnEntitySomewhereInSpawnPoints(name, spawns, true)
      end
      BindAis()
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
  store.game = nil  --otherwise every state contains all of the ones before it.
  store.game = Script.SaveGameState()
  if Net.Active() then
    store.execs = {}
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

  if exec.Ent.Side.Intruder then
    IntruderActed(exec)
  end

  if exec.Action.Name == "Identify Escapee" and not store.bFloodStarted then
    store.bFloodStarted = true
    store.bToldDenizensAboutFloodStart = true
    Tell("Denizens", "ui/dialog/Lvl03/Lvl_03_Alarm_Started_Denizens.json")
    Script.SetMusicParam("tension_level", 0.7)
  end

  if exec.Action.Name == "Signal Shift Change" then
    store.bShiftChange = true
  end

  if CheckWin() then
    return
  end

  --after any action, if this ent's Ap is 0, we can select the next ent for them
  if exec.Ent.ApCur == 0 then
    local nextEnt = GetEntityWithMostAP(exec.Ent.Side)
    if nextEnt and nextEnt.ApCur > 0 then
      if exec.Action.Type ~= "Move" then
        Script.Sleep(2)
      end
      Script.SelectEnt(nextEnt)
    end
  end
end

function IntruderActed(exec)
  local ent = exec.Ent
  if not store.bWaypointDown and GetDistanceBetweenEnts(ent, store.Waypoint) <= RescueRange then
    TakeFormula(ent)
  end

  if exec.Action.Name == "Hand Antidote" and exec.Target then
    StoreGear("", ent)
    StoreCondition("Carrying Antidote", ent, false)
    GiveFormula(exec.Target)
  end

  if ent.Conditions["Carrying Antidote"] and pointIsInSpawns(ent.Pos, "Escape") then
    Script.Sleep(2)
    GameOver("ui/dialog/Lvl03/Lvl_03_Victory_Intruders.json")
    return
  end

  for _, patient in pairs(Script.GetAllEnts()) do
    if patient.Name == "Patient" and GetDistanceBetweenEnts(ent, patient) <= RescueRange then
      Rescue(patient)
    end
  end
end

function TakeFormula(ent)
  store.bWaypointDown = true
  StoreWaypoint("Waypoint1", "", "", "", true)
  StoreRemove(store.Waypoint)
  -- Small enough that standing in it means standing in the way out.
  StoreWaypoint("Waypoint2", "intruders", Script.GetSpawnPointsMatching("Waypoint2")[1].Pos, 2, false)
  GiveFormula(ent)

  if store.bFloodStarted then
    Tell("Intruders", "ui/dialog/Lvl03/Lvl_03_Waypoint_Only_Intruders.json")
  else
    store.bFloodStarted = true
    store.bToldIntrudersAboutAlarm = true
    Tell("Intruders", "ui/dialog/Lvl03/Lvl_03_Waypoint_And_Alarm_Intruders.json")
  end
  Script.SetMusicParam("tension_level", 0.9)
end

-- The formula comes with Hand Antidote, which is gear, and no one can carry
-- more than one piece of gear.
function GiveFormula(ent)
  if ent.Gear and ent.Gear ~= "" then
    StoreGear("", ent)
  end
  StoreGear("Antidote", ent)
  StoreCondition("Carrying Antidote", ent, true)
end

function Rescue(patient)
  local pos = patient.Pos
  StoreWaypoint("Patient" .. patient.id, "", "", "", true)
  StoreRemove(patient)

  local name = "Infected"
  if store.nIntrudersFound == 0 or (store.nIntrudersFound < table.getn(Allies) and Script.Rand(5) > 2) then
    store.nIntrudersFound = store.nIntrudersFound + 1
    name = Allies[store.nIntrudersFound]
    Tell("Intruders", "ui/dialog/Lvl03/Lvl_03_Rescued_Intruder" .. store.nIntrudersFound .. ".json")
  else
    store.nMonstersFound = store.nMonstersFound + 1
    if store.nMonstersFound == 1 then
      Tell("Intruders", "ui/dialog/Lvl03/Lvl_03_Spawned_Infected1.json")
    else
      Tell("Intruders", "ui/dialog/Lvl03/Lvl_03_Spawned_Addl_Infected.json")
    end
  end
  StoreSpawn(name, pos)
  BindAis()
end

-- The Denizens win if every Intruder is dead, or the formula's carrier is.
function CheckWin()
  if store.victory then
    return true
  end
  local alive, carrier = false, false
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Side.Intruder and ent.HpCur > 0 then
      alive = true
      carrier = carrier or ent.Conditions["Carrying Antidote"]
    end
  end
  if not alive or (store.bWaypointDown and not carrier) then
    Script.Sleep(2)
    GameOver("ui/dialog/Lvl03/Lvl_03_Victory_Denizens.json")
    return true
  end
  return false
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
    elseif exec.script_gear then
      doGear(exec)
    elseif exec.script_condition then
      doCondition(exec)
    elseif exec.script_waypoint then
      doWaypoint(exec)
    else
      Script.DoExec(exec)
    end
  end
  -- What it spawned came back without the ais it was bound to.
  store.Bound = {}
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
    local checked = Net.CheckTurn(after, {"Bound"})
    if not (replayed and checked) then
      Script.DialogBox("ui/dialog/turn_mismatch.json")
    end
    if CheckGameOver() then
      return
    end
    Script.ShowMainBar(true)
    return
  end

  if round == 1 then
    return
  end

  if Side() == "Humans" then
    Script.ShowMainBar(false)
    Script.SetLosMode("intruders", "blind")
    Script.SetLosMode("denizens", "blind")
    if intruders then
      Script.SetVisibility("denizens")
      Script.DialogBox("ui/dialog/Lvl03/pass_to_denizens.json")
    else
      Script.SetVisibility("intruders")
      Script.DialogBox("ui/dialog/Lvl03/pass_to_intruders.json")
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

function intrudersOnRound()
  if store.bFloodStarted and not store.bToldIntrudersAboutAlarm then
    -- Tyree sounded it on his turn.
    store.bToldIntrudersAboutAlarm = true
    Tell("Intruders", "ui/dialog/Lvl03/Lvl_03_Alarm_Started_Intruders.json")
  end
end

function denizensOnRound()
  if store.bFloodStarted and not store.bToldDenizensAboutFloodStart then
    -- The Intruders took the formula, which sounded it.
    store.bToldDenizensAboutFloodStart = true
    Tell("Denizens", "ui/dialog/Lvl03/Lvl_03_Intruders_Got_To_Waypoint_Denizens.json")
    Script.SetMusicParam("tension_level", 0.7)
  end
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

function StoreGear(name, ent)
  local exec = {script_gear=true, name=name, entity=ent}
  store.execs[table.getn(store.execs) + 1] = exec
  doGear(exec)
end

function doGear(exec)
  Script.SetGear(exec.entity, exec.name)
end

function StoreCondition(name, ent, add)
  local exec = {script_condition=true, name=name, entity=ent, add=add}
  store.execs[table.getn(store.execs) + 1] = exec
  doCondition(exec)
end

function doCondition(exec)
  Script.SetCondition(exec.entity, exec.name, exec.add)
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

function GetDistanceBetweenEnts(ent1, ent2)
  return math.abs(ent1.Pos.X - ent2.Pos.X) + math.abs(ent1.Pos.Y - ent2.Pos.Y)
end

function TotalDeniCount()
  local count = 0
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Side.Denizen then
      count = count + 1
    end
  end
  return count
end

-- What the next shift can bring in: 10 less the staff still standing.
function ValueForReinforce()
  local value = 0
  for _, ent in pairs(Script.GetAllEnts()) do
    for _, entValue in pairs(ServitorEnts) do
      if ent.Name == entValue[1] then
        value = value + entValue[2]
      end
    end
  end
  return 10 - value
end

function pointIsInSpawns(pos, regexp)
  for _, sp in pairs(Script.GetSpawnPointsMatching(regexp)) do
    if pointIsInSpawn(pos, sp) then
      return true
    end
  end
  return false
end

function pointIsInSpawn(pos, sp)
  return pos.X >= sp.Pos.X and pos.X < sp.Pos.X + sp.Dims.Dx and pos.Y >= sp.Pos.Y and pos.Y < sp.Pos.Y + sp.Dims.Dy
end
