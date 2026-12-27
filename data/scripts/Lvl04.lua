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

function DoTutorials()
  --We should totally do some tutorials here.
  --It would be super cool.
end

function Side()
  if Net.Active() then
    return Net.Side()
  end
  return store.side
end

function OnStartup()
  if Net.Active() and CheckGameOver() then
    return
  end
  Script.PlayMusic("Haunts/Music/Adaptive/Bed 2")
  if not store.tension then
    store.tension = 0.0
  end
  Script.SetMusicParam("tension_level", store.tension)
  if Net.Active() then
    if Side() == "Denizens" then
      Script.SetVisibility("denizens")
    else
      Script.SetVisibility("intruders")
    end
  end
end

function Init(data)
  if Net.Active() then
    -- The Init() function will only be run by the player starting the game who
    -- is necessarily the Denizens player.
    side_choices = {"Denizens"}
  else
    side_choices = Script.ChooserFromFile("ui/start/versus/side.json")
  end

  -- check data.map == "random" or something else
  Script.LoadHouse("Lvl_04_Catacombs")
  store.tension = 0.1

  store.side = side_choices[1]
  if Side() == "Humans" or Net.Active() then
    Script.BindAi("denizen", "human")
    Script.BindAi("minions", "minions.lua")
    Script.BindAi("intruder", "human")
  else
    if Side() == "Denizens" then
      Script.BindAi("denizen", "human")
      Script.BindAi("minions", "minions.lua")
      Script.BindAi("intruder", "intruders.lua")
    end
    if Side() == "Intruders" then
      Script.BindAi("denizen", "denizens.lua")
      Script.BindAi("minions", "minions.lua")
      Script.BindAi("intruder", "human")
    end
  end

  --set these modular variables.
  store.MasterName = nil
  store.IntrudersPlacedBeaconLastTurn = false
  store.BeaconEnt = nil
  store.BeaconCount = 0
  store.nBeaconedRooms = 0
end

function intrudersSetup()
  if IsStoryMode() then
    intruder_names = {"Claire Murray", "Peter Chelios", "Tracy Latona"}
    intruder_spawn = Script.GetSpawnPointsMatching("Intruders_Start")
  -- else
  --   --permit all choices for normal vs play
  end 

  for _, name in pairs(intruder_names) do
    print("SCRIPT:", name)
    ent = Script.SpawnEntitySomewhereInSpawnPoints(name, intruder_spawn, false)
    Script.SetCondition(ent, "Pitch Black", true)
    Script.SetGear(ent, "Beacons")
  end

  -- Choose entry point here.
  Script.SaveStore()
end

function denizensSetup()
  
  Script.SetVisibility("denizens")
  master_spawn = Script.GetSpawnPointsMatching("Master_Start")
  Script.SpawnEntitySomewhereInSpawnPoints("Duchess Orlac", master_spawn, false)
  store.MasterName = "Duchess Orlac"
  Script.SelectEnt(GetMasterEnt())

  ServitorEnts = 
  {
    {"Umbral Fury", 1},
    {"Escaped Experiment", 2},
  }  

  -- Just like before the user gets a ui to place these entities, but this
  -- time they can place more, and this time they go into spawn points that
  -- match anything with the prefix "Servitor_".
  setLosModeToRoomsWithSpawnsMatching("denizens", "Servitors_Start")
  placed = Script.PlaceEntities("Servitors_Start", ServitorEnts, 0, 7)
  BindServitors()
end

-- The Denizens' own ais, for when the computer or a bot plays them.
function BindServitors()
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Name == store.MasterName then
      Script.BindAi(ent, "ch04/orlac.lua")
    elseif ent.Name == "Umbral Fury" then
      Script.BindAi(ent, "ch04/darkling.lua")
    elseif ent.Name == "Escaped Experiment" then
      Script.BindAi(ent, "ch04/bogeyman.lua")
    end
  end
end

-- Striking at the light drains Orlac, and she flees to her lair to recover.
function Retreat(ent, is_playback)
  local lair = Script.GetSpawnPointsMatching("Master_Start")[1]
  local taken = {}
  for _, e in pairs(Script.GetAllEnts()) do
    if e.Name ~= store.MasterName then
      taken[e.Pos.X .. "," .. e.Pos.Y] = true
    end
  end
  for x = lair.Pos.X, lair.Pos.X + lair.Dims.Dx - 1 do
    for y = lair.Pos.Y, lair.Pos.Y + lair.Dims.Dy - 1 do
      if not taken[x .. "," .. y] then
        Script.SetPosition(ent, {X = x, Y = y})
        Script.SetAp(ent, 0)
        if (is_playback or Side() == "Intruders") and not store.bToldIntrudersRetreat then
          store.bToldIntrudersRetreat = true
          -- Online they see this one when they replay her turn, which is
          -- otherwise quiet.
          local was_replaying = replaying
          replaying = false
          Script.DialogBox("ui/dialog/Lvl04/Lvl_04_Vampire_Teleport_Intruders.json")
          replaying = was_replaying
        elseif not is_playback and Side() ~= "Intruders" and not store.bToldDenizensRetreat then
          store.bToldDenizensRetreat = true
          Script.DialogBox("ui/dialog/Lvl04/Lvl_04_Vampire_Teleport_Denizens.json")
        end
        return
      end
    end
  end
end

function RoundStart(intruders, round)
  side = {Intruder = intruders, Denizen = not intruders, Npc = false, Object = false}

  Script.SetLosMode("intruders", "entities")
  Script.SetLosMode("denizens", "entities")

  if round == 1 then
    if intruders then
      intrudersSetup()     
    else
      Script.DialogBox("ui/dialog/Lvl04/Lvl_04_Opening_Denizens.json")
      store.tension = 0.3
      Script.SetMusicParam("tension_level", store.tension)
      denizensSetup()
    end

    if IsStoryMode() then
      DoTutorials()
    end

    if Side() ~= "Humans" then
      -- Against the computer the player only ever sees through their own
      -- side's eyes, whatever the computer's setup switched to.
      Script.SetVisibility(string.lower(Side()))
    end
    Script.EndPlayerInteraction()
    store.game = nil
    store.game = Script.SaveGameState()
    if Net.Active() then
      -- What the other player replays is what happens from here on.
      store.execs = {}
      Net.UpdateState(store.game)
    end
    return
  end

  if Net.Active() then
    if Side() == "Denizens" then
      denizensOnRound()
    else
      intrudersOnRound()
    end
  end

  store.game = nil
  store.game = Script.SaveGameState()
  SelectCharAtTurnStart(side)
  if Side() == "Humans" then
    if intruders then
      Script.SetVisibility("intruders")
    else
      Script.SetVisibility("denizens")
    end
    Script.ShowMainBar(true)
  else
    -- Against the computer the player only ever sees through their own
    -- side's eyes, whatever the computer's setup switched to.
    Script.SetVisibility(string.lower(Side()))
    Script.ShowMainBar(intruders == (Side() == "Intruders"))
  end

  -- We run the *OnRound() functions here so that they can modify data in the
  -- store and still have it saved to the game state that we upload to the
  -- server.
  store.game = nil
  if Net.Active() then
    store.game = Script.SaveGameState()
    -- What the other player replays is what happens from here on.
    store.execs = {}
    Net.UpdateState(store.game)
    if store.bAllCleansed then
      GameOver("ui/dialog/Lvl04/Lvl_04_Victory_Intruders.json")
    end
  else
    store.game = Script.SaveGameState()
  end
end

function SelectCharAtTurnStart(side)
  bDone = false
  if store.LastIntruderEnt then
    if side.Intruder then
      Script.SelectEnt(store.LastIntruderEnt)
      bDone = true
    end
  end  
  if store.LastDenizenEnt and not bDone then
    if side.Denizen then   
      Script.SelectEnt(store.LastDenizenEnt)
      bDone = true
    end  
  end   

  if not bDone then
    --select the dood with the most AP
    ent = GetEntityWithMostAP(side)
    if ent then
      Script.SelectEnt(ent)
    end
  end  
end

function GetEntityWithMostAP(side)
  entToSelect = nil
  for _, ent in pairs(Script.GetAllEnts()) do
    if (ent.Side.Intruder and side.Intruder) or (ent.Side.Denizen and side.Denizen) then   
      if entToSelect then    
        if entToSelect.ApCur < ent.ApCur then      
          entToSelect = ent
        end 
      else
        --first pass.  select this one.
        entToSelect = ent
      end
    end
  end
  return entToSelect
end

function OnMove(ent, path)
  return table.getn(path)
end

function BeaconCanSeeEnt(ent, lit)
  return BeaconCanSeePoint(ent.Pos, lit)
end

-- Cells any beacon can see.  Beacons never move, so this is only rebuilt when
-- one is placed or destroyed; rebuilding it for every action in a replayed
-- turn ran past the Lua execution limit.
litCache = {}
function LitCells()
  local beacons = {}
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Name == "Beacon" then
      table.insert(beacons, ent)
    end
  end
  local key = ""
  for _, b in pairs(beacons) do
    key = key .. b.Pos.X * 1000 + b.Pos.Y .. ","
  end
  if litCache.key ~= key then
    local lit = {}
    for _, b in pairs(beacons) do
      for _, p in pairs(Script.GetLos(b)) do
        lit[p.X * 1000 + p.Y] = true
      end
    end
    litCache = {key = key, cells = lit}
  end
  return litCache.cells
end

function BeaconCanSeePoint(pos, lit)
  return (lit or LitCells())[pos.X * 1000 + pos.Y] == true
end

function checkExec(exec, is_playback)
  SetActivatedRooms()

  if exec.Action.Name == "Place Beacon" then
    --An intruder placed a beacon
    store.IntrudersPlacedBeaconLastTurn = true

    IlluminateDenizens()
  end

  -- if exec.Action.Name == "Hand Beacons" then
  --   StoreGear("Beacons", exec.Target)
  --   doGear(gear_exec)    
  --   store.BeaconEnt = exec.Target
  --   --remove the carrying beacons gear from the exec ent.    
  --   -- StoreGear("", exec.Ent)
  --   doGear(gear_exec)
  -- end

  if exec.Action.Name == "Place Beacon" then
    if (store.Room1 or store.Room2 or store.Room3 or store.Room4 or store.Room5) and not store.bTalkedAboutBeaconInFirstRoom then
      store.bTalkedAboutBeaconInFirstRoom = true
      Script.SetMusicParam("tension_level", 0.4)  
      Script.DialogBox("ui/dialog/Lvl04/Lvl_04_First_Beacon_Intruders.json")
    end    
  end

  --deni's win when the intruder carrying the beacons is dead.
  if not AnyIntrudersAlive() then
    Script.Sleep(2)
    GameOver("ui/dialog/Lvl04/Lvl_04_Victory_Denizens.json")
  end 


  -- Only biting the Intruders themselves drains her, not biting their beacons
  -- or leeching from afar.
  local struck = exec.Action.Name == "Bite" and exec.Target and exec.Target.Name ~= "Beacon"
  if exec.Ent.Name == store.MasterName and struck then
    Retreat(exec.Ent, is_playback)
  end

  --if a denizen other than the master ended up in an illuminated area, taking an action sets their ap to 0
  if exec.Ent.Side.Denizen and not (exec.Ent.Name == store.MasterName) then
    --need to see if this ent moved into an illuminated space
    if BeaconCanSeeEnt(exec.Ent) then
    --yup. Need to give them the illuminated status and reduce their ap to at most 3.
      StoreCondition("Illuminated", exec.Ent, true)
      doCondition(condition_exec)
      Script.SetAp(exec.Ent, math.min(exec.Ent.ApCur, 3))
    else
    --nope.  remove illuminated from them
      StoreCondition("Illuminated", exec.Ent, false)
      doCondition(condition_exec)        
    end
  end   

  --after any action, if this ent's Ap is 0, we can select the next ent for them
  if not is_playback then
    if exec.Ent.ApCur == 0 then
      nextEnt = GetEntityWithMostAP(exec.Ent.Side)
      if nextEnt.ApCur > 0 then
        if exec.Action.Type ~= "Move" then
          Script.Sleep(2)
        end      
        Script.SelectEnt(nextEnt)
      end
    end
  end
end

function OnAction(intruders, round, exec)
  if store.execs == nil then
    store.execs = {}
  end
  store.execs[table.getn(store.execs) + 1] = exec
  checkExec(exec, replaying)
end

-- A chamber counts while a beacon lights it, and for good once it's cleansed.
function SetActivatedRooms()
  if not store.Cleansed then
    store.Cleansed = {}
  end
  local lit = {}
  store.BeaconCount = 0
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Name == "Beacon" then
      store.BeaconCount = store.BeaconCount + 1
      for i = 1, 5 do
        if pointIsInSpawns(ent.Pos, "Room" .. i) then
          lit[i] = ent.Pos
        end
      end
    end
  end

  store.nBeaconedRooms = 0
  for i = 1, 5 do
    local name = "Room" .. i
    StoreWaypoint(name, "intruders", Script.GetSpawnPointsMatching(name .. "_mid")[1].Pos, 5, false)
    store[name] = store.Cleansed[i] or lit[i] ~= nil
    if store[name] then
      store.nBeaconedRooms = store.nBeaconedRooms + 1
      StoreWaypoint(name, "", "", "", true)
    end
    -- The Denizens can see a beacon blazing in a chamber it hasn't cleansed yet.
    local light = "Light" .. i
    StoreWaypoint(light, "denizens", lit[i] or Script.GetSpawnPointsMatching(name .. "_mid")[1].Pos, 1, false)
    if store.Cleansed[i] or not lit[i] then
      StoreWaypoint(light, "", "", "", true)
    end
  end
end

-- At the start of the Intruders' turn: a chamber lit through two of the
-- Denizens' turns in a row is cleansed.  Returns true once all five are.
function CleanseRooms()
  if not store.LitTurns then
    store.LitTurns = {}
  end
  local all = true
  for i = 1, 5 do
    if not store.Cleansed[i] then
      if store["Room" .. i] then
        store.LitTurns[i] = (store.LitTurns[i] or 0) + 1
        store.Cleansed[i] = store.LitTurns[i] >= 2
      else
        store.LitTurns[i] = 0
      end
    end
    all = all and store.Cleansed[i]
  end
  return all
end

-- For the pass dialogs: chambers cleansed, and chambers lit but not yet
-- cleansed.
function RoomCounts()
  local cleansed = 0
  for i = 1, 5 do
    if store.Cleansed[i] then
      cleansed = cleansed + 1
    end
  end
  return {cleansed = cleansed, lit = store.nBeaconedRooms - cleansed}
end

function IlluminateDenizens()
  local lit = LitCells()
  for _, deniEnt in pairs(Script.GetAllEnts()) do
    if deniEnt.Side.Denizen  then
      --is this denizen entity within range of any beacons
      if BeaconCanSeeEnt(deniEnt, lit) then
        --this deni is illuminated
        StoreCondition("Illuminated", deniEnt, true)
        doCondition(condition_exec)
      else
        StoreCondition("Illuminated", deniEnt, false)
        doCondition(condition_exec)
      end
    end
  end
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
    bDone = false
    if exec.script_spawn then
      doSpawn(exec)
      bDone = true
    end
    if exec.script_gear then
      doGear(exec)
      bDone = true
    end
    if exec.script_condition then
      doCondition(exec)
      bDone = true
    end     
    if exec.script_teleport then
      doTeleport(exec)
      bDone = true
    end     
    if exec.script_waypoint then
      doWaypoint(exec)
      bDone = true
    end         
    if not bDone then
      Script.DoExec(exec)

      --will be used at turn start to try to reselect the last thing they acted with.
      if exec.Ent and exec.Ent.Side == "intruders" then
        store.LastIntruderEnt = exec.Ent
      end 
      if exec.Ent and exec.Ent.Side == "denizens" then
        store.LastDenizenEnt = exec.Ent
      end 
    end
    -- Online DoExec runs OnAction already.
    if exec.Ent and not Net.Active() then
      checkExec(exec, true)
    end
  end
end

function eitherOnRound()
  --if the Duchess Orlac is dead, respawn her
  ent = GetMasterEnt()
  if ent then
    if ent.HpCur <= 0 then
      StoreSpawn(store.MasterName, Script.GetSpawnPointsMatching("Master_Start")[1].Pos)        
    end
  else
    --no ent.  make one.
    StoreSpawn(store.MasterName, Script.GetSpawnPointsMatching("Master_Start")[1].Pos)
  end
end

function denizensOnRound()
  SetActivatedRooms()
  Script.DialogBox("ui/dialog/Lvl04/pass_to_denizens.json", RoomCounts())

  if store.bTalkedAboutBeaconInFirstRoom and not store.bToldDenisAboutFirstBeacon then
    store.bToldDenisAboutFirstBeacon = true
    Script.DialogBox("ui/dialog/Lvl04/Lvl_04_First_Beacon_Denizens.json")
  end

  value = ValueForReinforce() 
  if value > 0 and store.IntrudersPlacedBeaconLastTurn then
    Script.SetVisibility("denizens")
    setLosModeToRoomsWithSpawnsMatching("denizens", "Servitors_Start")
    placed = Script.PlaceEntities("Servitors_Start", ServitorEnts, 0, value)
    BindServitors()
    Script.SetLosMode("denizens", "entities")    
  end

  eitherOnRound()
end

function intrudersOnRound()
  SetActivatedRooms()
  if CleanseRooms() then
    store.bAllCleansed = true
    -- Online the turn has to have started before it can end the game; see
    -- RoundStart.
    if not Net.Active() then
      Script.Sleep(2)
      GameOver("ui/dialog/Lvl04/Lvl_04_Victory_Intruders.json")
    end
    return
  end
  store.IntrudersPlacedBeaconLastTurn = false

  if not store.InitialPassToIntrudersDone then
    store.InitialPassToIntrudersDone = true
    Script.DialogBox("ui/dialog/Lvl04/pass_to_intruders_initial.json")        
  else
    Script.DialogBox("ui/dialog/Lvl04/pass_to_intruders.json", RoomCounts())
  end

  if not store.bDoneIntruderIntro then
    store.bDoneIntruderIntro = true
    Script.DialogBox("ui/dialog/Lvl04/Lvl_04_Opening_Intruders.json")
    Script.FocusPos(Script.GetSpawnPointsMatching("Intruders_Start")[1].Pos)
  end

  eitherOnRound()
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
    -- cur = Script.SaveGameState()
    state, execs, after = Net.LatestStateAndExecs()
    replaying = true
    -- Whatever they sent, the replay has to get as far as the check.
    local replayed = Net.Replay(function()
      DoPlayback(state, execs, intruders)
    end)
    replaying = false
    -- The turn ends the way it ended here, whatever they say.
    local checked = Net.CheckTurn(after, {"bToldIntrudersRetreat", "bToldDenizensRetreat"})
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

  bSkipOtherChecks = false  --Resets this every round

  if Side() == "Humans" then
    Script.ShowMainBar(false)
    Script.SetLosMode("intruders", "blind")
    Script.SetLosMode("denizens", "blind")
    if intruders then
      Script.SetVisibility("denizens")
    else
      Script.SetVisibility("intruders")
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

function StoreSpawn(name, spawnPos)
  spawn_exec = {script_spawn=true, name=name, pos=spawnPos}
  store.execs[table.getn(store.execs) + 1] = spawn_exec
  return doSpawn(spawn_exec)
end

function doSpawn(spawnExec)
  return Script.SpawnEntityAtPosition(spawnExec.name, spawnExec.pos)
end

function StoreGear(name, ent)
  gear_exec = {script_gear=true, name=name, entity=ent}
  store.execs[table.getn(store.execs) + 1] = gear_exec
end

function doGear(gearExec)
  Script.SetGear(gearExec.entity, gearExec.name)
end


function StoreTeleport(ent, pos)
  teleport_exec = {script_teleport=true, entity=ent, position=pos}
  store.execs[table.getn(store.execs) + 1] = teleport_exec
end

function doTeleport(teleExec)
  Script.SetPosition(teleExec.entity, teleExec.position)
end
              

function StoreCondition(name, ent, addCondition)
  condition_exec = {script_condition=true, name=name, entity=ent, add=addCondition}
  -- store.execs[table.getn(store.execs) + 1] = condition_exec
end

function doCondition(conditionExec)
  Script.SetCondition(conditionExec.entity, conditionExec.name, conditionExec.add)
end

function StoreDespawn(ent)
  despawn_exec = {script_despawn=true, entity=ent}
  store.execs[table.getn(store.execs) + 1] = despawn_exec
end

function GetDistanceBetweenEnts(ent1, ent2)
  v1 = ent1.Pos.X - ent2.Pos.X
  if v1 < 0 then
    v1 = 0-v1
  end
  v2 = ent1.Pos.Y - ent2.Pos.Y
  if v2 < 0 then
    v2 = 0-v2
  end
  return v1 + v2
end

function GetDistanceBetweenPoints(pos1, pos2)
  v1 = pos1.X - pos2.X
  if v1 < 0 then
    v1 = 0-v1
  end
  v2 = pos1.Y - pos2.Y
  if v2 < 0 then
    v2 = 0-v2
  end
  return v1 + v2
end

function ValueForReinforce()
  --The denizens get to reinforce after each waypoint goes down.
  --They get 7 - (value of units on the board) + (1 for each chamber lit)

  nTotalValueOnBoard = 0
  for _, ent in pairs(Script.GetAllEnts()) do
    for _, entValue in pairs(ServitorEnts) do
      if ent.Name == entValue[1] then
        nTotalValueOnBoard = nTotalValueOnBoard + entValue[2]
      end 
    end
  end
  nAmountToReturn = (7 - nTotalValueOnBoard) + store.nBeaconedRooms
  if nAmountToReturn <= 0 then
    nAmountToReturn = 0
  end
  return nAmountToReturn
end

function pointIsInSpawns(pos, regexp)
  sps = Script.GetSpawnPointsMatching(regexp)
  for _, sp in pairs(sps) do
    if pointIsInSpawn(pos, sp) then
      return true
    end
  end
  return false
end

function pointIsInSpawn(pos, sp)
  return pos.X >= sp.Pos.X and pos.X < sp.Pos.X + sp.Dims.Dx and pos.Y >= sp.Pos.Y and pos.Y < sp.Pos.Y + sp.Dims.Dy
end

function AnyIntrudersAlive()
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Side.Intruder and ent.Name ~= "Beacon" and ent.HpCur > 0 then
      return true
    end
  end
  return false  
end

function StoreWaypoint(wpname, wpside, wppos, wpradius, wpremove)
  waypoint_exec = {script_waypoint=true, name=wpname, side=wpside, pos=wppos, radius=wpradius, remove=wpremove}
  -- store.execs[table.getn(store.execs) + 1] = waypoint_exec
  doWaypoint(waypoint_exec)
end

function doWaypoint(waypointExec)
  if waypointExec.remove then
    return Script.RemoveWaypoint(waypointExec.name)
  else
    return Script.SetWaypoint(waypointExec.name, waypointExec.side, waypointExec.pos, waypointExec.radius)
  end
end

function GetMasterEnt()
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Name == store.MasterName then
      return ent
    end
  end
end