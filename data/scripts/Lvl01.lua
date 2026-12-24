-- The Tyrees come for Cornelius Bosch.
--
-- Bosch's research is in three parts, and the Intruders take each in turn by
-- ending an action within ObjectiveRange of it: the ritual notes on a table,
-- the orb of spirits in a chest and the ectoplasmic prism in a mirror.  Each
-- is somewhere among its spawn points, and only the one they're after is
-- there.  Taking the third wins.  The Denizens win if every Intruder dies.
--
-- Each time a part is taken the Denizens call up more servitors at the start
-- of their next turn.  If Bosch dies he rises as a ghost at the start of the
-- Denizens' next turn, and the ghost rises again each time it's destroyed.

ObjectiveRange = 3
Objectives = {
  {spawns = "Waypoint1", name = "Table"},
  {spawns = "Waypoint2", name = "Chest"},
  {spawns = "Waypoint3", name = "Mirror"},
}
ServitorEnts = {
  {"Angry Shade", 1},
  {"Lost Soul", 1},
}
Servitors = 7
-- More servitors for each part taken.
ReinforceBonus = 2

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

  Script.LoadHouse("Lvl_01_Haunted_House")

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

  store.MasterName = "Bosch"
  store.taken = 0
  store.toldTaken = 0
  store.reinforced = 0
  store.execs = {}
  NextObjective()
  store.execs = {}
end

function intrudersSetup()
  local spawn = Script.GetSpawnPointsMatching("Intruders_Start")
  if Side() ~= "Denizens" then
    Script.FocusPos(spawn[1].Pos)
  end
  for _, name in pairs({"Teen", "Occultist", "Ghost Hunter"}) do
    Script.SpawnEntitySomewhereInSpawnPoints(name, spawn, false)
  end
end

function denizensSetup()
  Script.FocusPos(Script.GetSpawnPointsMatching("Master_Start")[1].Pos)
  Script.SetVisibility("denizens")
  setLosModeToRoomsWithSpawnsMatching("denizens", "Master_.*")
  Script.PlaceEntities("Master_.*", {{store.MasterName, 1}}, 1, 1)
  setLosModeToRoomsWithSpawnsMatching("denizens", "Servitors_Start1")
  Script.PlaceEntities("Servitors_Start1", ServitorEnts, 0, Servitors)
end

function RoundStart(intruders, round)
  turn_started = false
  if store.execs == nil then
    store.execs = {}
  end
  side = {Intruder = intruders, Denizen = not intruders, Npc = false, Object = false}

  if round == 1 then
    if intruders then
      Tell("Intruders", "ui/dialog/Lvl01/Opening_Intruders.json")
      intrudersSetup()
    else
      Tell("Denizens", "ui/dialog/Lvl01/Opening_Denizens.json")
      denizensSetup()
    end
    Script.SetLosMode("intruders", "entities")
    Script.SetLosMode("denizens", "entities")
    if Side() ~= "Humans" then
      -- Against the computer the player only ever sees through their own
      -- side's eyes, whatever the computer's setup switched to.
      Script.SetVisibility(string.lower(Side()))
    end
    Script.EndPlayerInteraction()
    SendTurnStart()
    return
  end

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

  if not intruders and (not Net.Active() or Side() == "Denizens") then
    Reinforce()
  end

  Script.SetLosMode("intruders", "entities")
  Script.SetLosMode("denizens", "entities")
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

-- At the start of the Denizens' turn: Bosch rises if he's dead, and for each
-- part taken since their last turn they place more servitors near where the
-- next one is kept.
function Reinforce()
  if not MasterIsAlive() then
    if store.MasterName == "Bosch" then
      store.MasterName = "Bosch's Ghost"
      store.bTellIntrudersBoschRose = true
      Tell("Denizens", "ui/dialog/Lvl01/Bosch_Rises_Denizens.json")
    end
    Script.SpawnEntitySomewhereInSpawnPoints(store.MasterName, Script.GetSpawnPointsMatching("Master_Start"), false)
  end

  while store.reinforced < store.taken and store.reinforced < 2 do
    store.reinforced = store.reinforced + 1
    local spawns = "Servitors_Start" .. (store.reinforced + 1)
    Script.SetVisibility("denizens")
    setLosModeToRoomsWithSpawnsMatching("denizens", spawns)
    Script.PlaceEntities(spawns, ServitorEnts, 0, ValueForReinforce())
    Script.SetLosMode("denizens", "entities")
  end
end

-- What the Denizens can place: what they started with less what they still
-- have, and ReinforceBonus more for each part taken.
function ValueForReinforce()
  local value = 0
  for _, ent in pairs(Script.GetAllEnts()) do
    for _, entValue in pairs(ServitorEnts) do
      if ent.Name == entValue[1] then
        value = value + entValue[2]
      end
    end
  end
  return Servitors - value + ReinforceBonus * store.taken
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
  if ent.Side.Intruder and ent.Pos and ent.HpCur > 0 and Distance(ent.Pos, store.ObjectivePos) <= ObjectiveRange then
    Take()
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

-- The Intruders take the part they're after.
function Take()
  store.taken = store.taken + 1
  if store.taken == table.getn(Objectives) then
    Tension(0.7)
    Script.Sleep(2)
    GameOver("ui/dialog/Lvl01/Victory_Intruders.json")
    return
  end
  Tension(0.1 + 0.2 * store.taken)
  if store.taken == 1 then
    Tell("Intruders", "ui/dialog/Lvl01/First_Waypoint_Down_Intruders.json")
  else
    Tell("Intruders", "ui/dialog/Lvl01/Second_Waypoint_Down_Intruders.json")
  end
  NextObjective()
end

-- Puts the next part somewhere among its spawn points, and marks it for both
-- sides.
function NextObjective()
  local o = Objectives[store.taken + 1]
  local spawns = Script.GetSpawnPointsMatching(o.spawns)
  local pos = spawns[Script.Rand(table.getn(spawns))].Pos
  store.ObjectivePos = pos
  StoreSpawn(o.name, pos)
  StoreWaypoint("Objective", "intruders", pos, ObjectiveRange, false)
  StoreWaypoint("Guard", "denizens", pos, ObjectiveRange, false)
end

function Tension(t)
  store.tension = t
  Script.SetMusicParam("tension_level", t)
end

function CheckWin()
  if store.victory then
    return true
  end
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Side.Intruder and ent.HpCur > 0 then
      return false
    end
  end
  Script.Sleep(2)
  GameOver("ui/dialog/Lvl01/Victory_Denizens.json")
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
    elseif exec.script_waypoint then
      doWaypoint(exec)
    else
      Script.DoExec(exec)
    end
  end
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

  if round == 1 then
    return
  end

  if Side() == "Humans" then
    Script.ShowMainBar(false)
    Script.SetLosMode("intruders", "blind")
    Script.SetLosMode("denizens", "blind")
    if intruders then
      Script.SetVisibility("denizens")
      Script.DialogBox("ui/dialog/Lvl01/pass_to_denizens.json")
    else
      Script.SetVisibility("intruders")
      Script.DialogBox("ui/dialog/Lvl01/pass_to_intruders.json")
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

-- What the Denizens hear at the start of their turn.
function denizensOnRound()
  if store.taken > store.toldTaken then
    store.toldTaken = store.taken
    if store.taken == 1 then
      Tell("Denizens", "ui/dialog/Lvl01/First_Waypoint_Down_Denizens.json")
    else
      Tell("Denizens", "ui/dialog/Lvl01/Second_Waypoint_Down_Denizens.json")
    end
  end
end

-- And the Intruders at the start of theirs.
function intrudersOnRound()
  if store.bTellIntrudersBoschRose then
    store.bTellIntrudersBoschRose = false
    Tell("Intruders", "ui/dialog/Lvl01/Bosch_Rises_Intruders.json")
  end
end

function MasterIsAlive()
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Name == store.MasterName and ent.HpCur > 0 then
      return true
    end
  end
  return false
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
