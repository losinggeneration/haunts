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
  if not Net.Active() or CheckGameOver() then
    return
  end
  Script.SetVisibility(string.lower(Side()))
end

function Init(data)
  if Net.Active() then
    -- Only the player starting the game runs Init(), and they're the Denizens.
    side_choices = {"Denizens"}
  else
    side_choices = Script.ChooserFromFile("ui/start/versus/side.json")
  end

  -- check data.map == "random" or something else
  Script.LoadHouse("Lvl_07_Waxworks")  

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

  wax_intruder_spawns = Script.GetSpawnPointsMatching("Wax_Intruder")
  store.ActiveWaypoints = {}
  i = 1
  for _, spawn in pairs(wax_intruder_spawns) do
    if i < 10 then
      str = "Wax_Intruder0"
    else
      str = "Wax_Intruder"
    end
    Script.SpawnEntityAtPosition(str .. i, spawn.Pos)
    Script.SetWaypoint("Waypoint" .. i , "intruders", spawn.Pos, 1)
    store.ActiveWaypoints[i] = i
    i = i + 1
    -- There are more spawns than figures.
    if i > 18 then
      break
    end
  end
  store.WaypointCount = i

  --we will incorporate some randomness here.
  store.MaxWaxIntruders = WaxIntruderCount()
end

function intrudersSetup()

  intruder_names = {"Reporter", "Teen"}
  intruder_spawn = Script.GetSpawnPointsMatching("Intruders_Start") 

  for _, name in pairs(intruder_names) do
    ent = Script.SpawnEntitySomewhereInSpawnPoints(name, intruder_spawn, false)
    Script.BindAi(ent, "ch07/searcher.lua")
  end

  Script.SaveStore()
end

function denizensSetup()
  Script.SetVisibility("denizens")

  master_spawn = Script.GetSpawnPointsMatching("Escape")
  ent = Script.SpawnEntitySomewhereInSpawnPoints("The Maestro", master_spawn, false)
  -- The camera would give away where the computer put its master.
  if Side() ~= "Intruders" then
    Script.FocusPos(ent.Pos)
  end

  store.MasterName = "The Maestro"
  ServitorEnts = 
  {
    {"Mimic", 1},
  }  

  setLosModeToRoomsWithSpawnsMatching("denizens", "Wax_Denizen_1")
  placed = Script.PlaceEntities("Wax_Denizen_1", ServitorEnts, 0,2)
  setLosModeToRoomsWithSpawnsMatching("denizens", "Wax_Denizen_2")
  placed = Script.PlaceEntities("Wax_Denizen_2", ServitorEnts, 0,2)
  setLosModeToRoomsWithSpawnsMatching("denizens", "Wax_Denizen_3")
  placed = Script.PlaceEntities("Wax_Denizen_3", ServitorEnts, 0,2)

  SaveDeniPositions()
  --put wax dudes in the rest of the deni spawnpoints
  i = 1
  storagePos = Script.GetSpawnPointsMatching("Wax_Storage")[1].Pos
  for _, spawn in pairs(Script.GetSpawnPointsMatching("Wax_Denizen.*")) do
    if i < 10 then
      str = "Wax_Denizen0"
    else
      str = "Wax_Denizen"
    end
    if not GetEntAtPos(spawn.Pos) then
      Script.SpawnEntityAtPosition(str .. i, spawn.Pos)
    else
      --There's a mimic here.  Store the wax version
      Script.SpawnEntityAtPosition(str .. i, storagePos)
      storagePos.X = storagePos.X + 1
    end
    i = i + 1
    if i > 20 then 
      i = 1
    end
  end
end

function RoundStart(intruders, round)
  turn_started = false
  if store.execs == nil then
    store.execs = {}
  end
  side = {Intruder = intruders, Denizen = not intruders, Npc = false, Object = false}

  if round == 1 then
    if intruders then
      intrudersSetup()     
    else
      Script.DialogBox("ui/dialog/Lvl07/Lvl_07_Opening_Denizens.json")
      denizensSetup()
    end
    Script.SetLosMode("intruders", "blind")
    Script.SetLosMode("denizens", "blind")

    if IsStoryMode() then
      DoTutorials()
    end

    Script.EndPlayerInteraction()
    SendTurnStart()
    return
  end

  if Net.Active() then
    if intruders then
      intrudersOnRound()
    else
      denizensOnRound()
      -- The wax figures the Intruders saw turn back into mimics.  They only
      -- turned to wax after round 2.
      if round > 2 then
        SwapDenizens(true)
      end
    end
  end

  if not intruders then
    masterEnt = GetEntWithName(store.MasterName)
    -- TurnStart has to match this.
    --any mimics that start out near the maestro have extra AP
    for _, ent in pairs(Script.GetAllEnts()) do
      if ent.Name == "Mimic" and masterEnt then  --the maestro might be dead
        if GetDistanceBetweenEnts(ent, masterEnt) <= 10 then
          Script.SetAp(ent, 12)
        end
      end 
    end 
  end

  store.game = nil  --otherwise every state contains all of the ones before it.
  store.game = Script.SaveGameState()
  SelectCharAtTurnStart(side)
  if Side() == "Humans" then
    Script.SetLosMode("intruders", "entities")
    Script.SetLosMode("denizens", "entities")
    if intruders then
      Script.SetVisibility("intruders")
    else
      Script.SetVisibility("denizens")
    end
    Script.ShowMainBar(true)
  else
    Script.SetLosMode("intruders", "entities")
    Script.SetLosMode("denizens", "entities")
    Script.SetVisibility(string.lower(Side()))
    Script.ShowMainBar(intruders == (Side() == "Intruders"))
  end
  SendTurnStart()
end

-- Online, the other player replays this turn starting from here.
function SendTurnStart()
  if Net.Active() then
    store.game = nil
    store.game = Script.SaveGameState()
    store.execs = {}
    Net.UpdateState(store.game)
  end
  turn_started = true
end

function OnMove(ent, path)
  return table.getn(path)
end

function OnAction(intruders, round, exec)
  -- Check for players being dead here
  if store.execs == nil then
    store.execs = {}
  end
  store.execs[table.getn(store.execs) + 1] = exec

  --a mimic attacking will prevent it from switching back to wax.  Nothing
  --gets replayed against the computer or online, so it's marked now.
  RevealIfAttacked(exec)

  --if the intruders got near a wax intruder, check and see if this is real intruder.
  if intruders and not store.bVictimFound then
    ent = FreeingEnt(exec.Ent)
    if ent then
      index = tonumber(string.sub(ent.Name, -2))
      if store.ActiveWaypoints[index] > 0 then
          --remove this waypoint
          StoreWaypoint("Waypoint" .. index, "", "", "", true)
          store.ActiveWaypoints[index] = 0
        if IsThisTheIntruder() then
          store.bVictimFound = true
          Script.DialogBox("ui/dialog/Lvl07/Lvl_07_Intruders_Found_Victim_Intruders.json")
          --remove all the waypoints.  select an exit.  Mark it.
          --there can be more wax figures than waypoints, so go by the waypoints.
          for i, active in pairs(store.ActiveWaypoints) do
            if active > 0 then
              StoreWaypoint("Waypoint" .. i, "", "", "", true)    
            end
          end
          i = Script.Rand(3)
          spawns = Script.GetSpawnPointsMatching("Escape")
          store.EscapePoint = spawns[i].Pos
          StoreWaypoint("Escape", "intruders", store.EscapePoint, 3, false)
          --replace the wax intruder with the real one.
          pos = ent.Pos
          StoreDespawn(ent)
          ent = StoreSpawn("Collector", pos)
          if ent then
            Script.BindAi(ent, "ch07/searcher.lua")
          end
        end
      end
    end
  end

  --The big check: Have the intruders won.
  if store.bVictimFound then
    if intruders and exec.Ent and exec.Ent.Name == "Collector" then
      if GetDistanceBetweenPoints(exec.Ent.Pos, store.EscapePoint) <= 3 then
        --Bozeman got out.  Game over.
        Script.Sleep(2)
        GameOver("ui/dialog/Lvl07/Lvl_07_Victory_Intruders.json")
      end
    end
  end  

  --deni's win when all intruders are dead, or Bozeman is once he's found.
  if not AnyIntrudersAlive() or (store.bVictimFound and not CollectorAlive()) then
    Script.Sleep(2)
    GameOver("ui/dialog/Lvl07/Lvl_07_Victory_Denizens.json")
  end 

  --after any action, if this ent's Ap is 0, we can select the next ent for them
  if exec.Ent.ApCur == 0 then
    nextEnt = GetEntityWithMostAP(exec.Ent.Side)
    if nextEnt.ApCur > 0 then
      if exec.Action.Type ~= "Move" then
        Script.Sleep(2)
      end
    end
  end
end

function RoundEnd(intruders, round)
  TurnEnd(intruders, round)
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
    -- Whatever they sent, the replay has to get as far as the check.  It ends
    -- the way the level ends their turns, unless it ended the game before that.
    local replayed = Net.Replay(function()
      DoPlayback(state, execs, intruders)
      if not store.victory then
        TurnEnd(not intruders, intruders and round + 1 or round)
      end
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
    -- Back to mimics before the Denizens' turn starts, a mimic spawned
    -- during RoundStart misses having its ai woken up.
    if not intruders and round > 1 then
      SwapDenizens(true)
    end
    Script.ShowMainBar(true)
    return
  end

  if round == 1 then
    return
  end

  -- Against the computer there is no one to pass to and nothing to replay.
  local humans = store.side == "Humans"
  if humans then
    Script.ShowMainBar(false)
    Script.SetLosMode("intruders", "blind")
    Script.SetLosMode("denizens", "blind")
    if intruders then
      Script.SetVisibility("denizens")
    else
      Script.SetVisibility("intruders")
    end
  end

  if intruders then
    Script.DialogBox("ui/dialog/Lvl07/pass_to_denizens.json")
    denizensOnRound()
  else
    Script.DialogBox("ui/dialog/Lvl07/pass_to_intruders.json")
    intrudersOnRound()
  end

  if humans then
    DoPlayback(store.game, store.execs, intruders)
  end
  store.execs = {}

  store.execs = {}
  SwapDenizens(intruders)
  store.execs = {}
end

-- The start of the Denizens' turn, before they see the Intruders' turn.
function denizensOnRound()
  if store.bVictimFound and not store.bToldDenizensAboutVictim then
    store.bToldDenizensAboutVictim = true
    Script.DialogBox("ui/dialog/Lvl07/Lvl_07_Intruders_Found_Victim_Denizens.json")
  end
end

-- The start of the Intruders' turn, before they see the Denizens' turn.
function intrudersOnRound()
  if not store.bDoneIntruderIntro then
    store.bDoneIntruderIntro = true
    Script.DialogBox("ui/dialog/Lvl07/Lvl_07_Opening_Intruders.json")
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
  -- Moves are only valid through what the side can see.
  Script.SetLosMode("intruders", "entities")
  Script.SetLosMode("denizens", "entities")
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
    if exec.script_despawn then
      deSpawn(exec)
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
    if exec.script_setPos then
      doSetPos(exec)
      bDone = true
    end         
    if exec.script_waypoint then
      doWaypoint(exec)
      bDone = true
    end      
    if not bDone then
      Script.DoExec(exec)

      RevealIfAttacked(exec)

      --will be used at turn start to try to reselect the last thing they acted with.
      if exec.Ent and exec.Ent.Side == "intruders" then
        LastIntruderEnt = exec.Ent
      end 
      if exec.Ent and exec.Ent.Side == "denizens" then
        LastDenizenEnt = exec.Ent
      end 
    end
  end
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
  gear_exec = {script_gear=true, name=name, entity=ent, add=addGear}
  store.execs[table.getn(store.execs) + 1] = gear_exec
  doGear(gear_exec)
end

function doGear(gearExec)
  Script.SetGear(gearExec.entity, gearExec.name)
end

-- Nothing here stores conditions, but replays handle them, so it must exist.
function doCondition(conditionExec)
  Script.SetCondition(conditionExec.entity, conditionExec.name, conditionExec.add)
end

function StoreDespawn(ent)
  despawn_exec = {script_despawn=true, entity=ent}
  store.execs[table.getn(store.execs) + 1] = despawn_exec
  deSpawn(despawn_exec)
end

function deSpawn(despawnExec)
  if not despawnExec.entity then
    return
  end
  if despawnExec.entity.Name == "Mimic" then
    Script.SetHp(despawnExec.entity, 0)
    if not quiet then
      Script.PlayAnimations(despawnExec.entity, {"defend", "killed"})
    end
    Script.SetPosition(despawnExec.entity, Script.GetSpawnPointsMatching("Dead_People")[1].Pos)
  else
    if string.find(despawnExec.entity.Name, "Wax_Intruder") then  --only happens when the intruders find the victim
      temp = Script.GetSpawnPointsMatching("Dead_People")[1]
      temp.Pos.X = temp.Pos.X + 1
      Script.SetPosition(despawnExec.entity, temp.Pos)
    else  --storing a wax denizen
      --Despawning a wax figure.  these are objects and need to be stored.
      storage = Script.GetSpawnPointsMatching("Wax_Storage")[1]
      storage.Pos.X = storage.Pos.X + store.DeathCounter
      store.DeathCounter = store.DeathCounter + 1
      Script.SetPosition(despawnExec.entity, storage.Pos)
    end
  end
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

-- A mimic that attacks an Intruder can't turn back into wax.  Laughing with
-- the other mimics is a Basic Attack too, but that doesn't give it away.
function RevealIfAttacked(exec)
  if exec.Ent and exec.Ent.Name == "Mimic" and exec.Action.Type == "Basic Attack" then
    if exec.Target and exec.Target.Side.Intruder then
      Script.SetCondition(exec.Ent, "Revealed", true)
    end
  end
end

function CollectorAlive()
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Name == "Collector" and ent.HpCur and ent.HpCur > 0 then
      return true
    end
  end
  return false
end

function AnyIntrudersAlive()
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Side.Intruder and ent.HpCur > 0 then
      return true
    end
  end
  return false  
end

function StoreWaypoint(wpname, wpside, wppos, wpradius, wpremove)
  waypoint_exec = {script_waypoint=true, name=wpname, side=wpside, pos=wppos, radius=wpradius, remove=wpremove}
  store.execs[table.getn(store.execs) + 1] = waypoint_exec
  doWaypoint(waypoint_exec)
end

function doWaypoint(waypointExec)
  if waypointExec.remove then
    print("happy")
    return Script.RemoveWaypoint(waypointExec.name)
  else
    return Script.SetWaypoint(waypointExec.name, waypointExec.side, waypointExec.pos, waypointExec.radius)
  end
end

function StoreSetPos(ent, setPos)
  setpos_exec = {script_setPos=true, entity=ent, pos=setPos}
  store.execs[table.getn(store.execs) + 1] = setpos_exec
  return doSetPos(setpos_exec)
end

function doSetPos(SetPosExec)
   return Script.SetPosition(SetPosExec.entity, SetPosExec.pos)
end

function IsThisTheIntruder()
  if not store.nCount then
    store.nCount = WaxIntruderCount()
  else
    store.nCount = store.nCount - 1
  end
  nMax = store.MaxWaxIntruders
  nWinner = Script.Rand(nMax)
  --last wax intruder.  Has to be winner.
  if store.nCount == 1 then
    return true
  end
  if store.nCount == nMax then
    return false  --first one can't be the victim
  end
  for i = 1, nMax - store.nCount, 1 do 
    if i == nWinner then
      return true
    end
    i = i + 1
  end
  return false
end

function FreeingEnt(intruderEnt)
  for _, ent in pairs(Script.GetAllEnts()) do
    if string.find(ent.Name, "Wax_Intruder") then
      if GetDistanceBetweenEnts(intruderEnt, ent) <= 3 then
        return ent
      end
    end
  end
end

function WaxIntruderCount()
  i = 0
  for _, ent in pairs(Script.GetAllEnts()) do
    if string.find(ent.Name, "Wax_Intruder") then
      i = i + 1
    end 
  end

  return i
end

function SaveDeniPositions()
  store.DeniPositions = {}
  store.MimicCount = 0
  --Now we have to get creative.
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Name == "Mimic" then
      store.DeniPositions[table.getn(store.DeniPositions) + 1] = ent.Pos
      store.MimicCount = store.MimicCount + 1 
    end
  end
end

function SwapDenizens(bToEnts)
  if bToEnts then  --move wax into storage.  Spawn mimics
    store.DeathCounter = 0
    for _, pos in pairs(store.DeniPositions) do 
      -- Nothing is there if a revealed mimic died and is gone.
      local ent = GetEntAtPos(pos)
      if ent and ent.Name ~= "Mimic" then
        StoreDespawn(ent)
        StoreSpawn("Mimic", pos)
      else
        store.DeathCounter = store.DeathCounter + 1
      end
    end
  else --despawn mimics.  Get out wax
    SaveDeniPositions()
    StoragePos = Script.GetSpawnPointsMatching("Wax_Storage")[1].Pos
    for _, ent in pairs(Script.GetAllEnts()) do
      if ent.Name == "Mimic" then
        if not ent.Conditions["Revealed"] then
          pos = ent.Pos
          StoreDespawn(ent)
          StoreSetPos(GetEntAtPos(StoragePos), pos)
        end
        StoragePos.X = StoragePos.X + 1
      end
    end
  end
end

function GetEntAtPos(pos)
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Pos.X == pos.X and ent.Pos.Y == pos.Y then
      return ent 
    end
  end
end

function GetEntWithName(name)
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Name == name then
      return ent
    end
  end
end

function SelectCharAtTurnStart(side)
  bDone = false
  if LastIntruderEnt then
    if side.Intruder then
      Script.SelectEnt(LastIntruderEnt)
      bDone = true
    end
  end  
  if LastDenizenEnt and not bDone then
    if side.Denizen then     
      Script.SelectEnt(LastDenizenEnt)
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

-- What this level does to ent when its side's turn starts, beyond what always
-- happens.  Online the other player's turns get checked against it.
function TurnStart(ent)
  -- Wax figures go into storage when they turn back into mimics.
  if string.find(ent.Name, "Wax_Denizen") then
    return {Moves = true}
  end
  local master = GetEntWithName(store.MasterName)
  if ent.Name == "Mimic" and master and GetDistanceBetweenEnts(ent, master) <= 10 then
    return {Ap = 12}
  end
end

-- Online, what the other player's level spawned when their turn started has
-- to be something it could have: mimics come back where the wax figures were,
-- and like TurnStart the ones near the Maestro can have more Ap.
function TurnStartSpawn(name, pos)
  if name ~= "Mimic" or not store.DeniPositions then
    return false
  end
  for _, p in pairs(store.DeniPositions) do
    if p.X == pos.X and p.Y == pos.Y then
      local master = GetEntWithName(store.MasterName)
      if master and GetDistanceBetweenPoints(pos, master.Pos) <= 10 then
        return {Ap = 12}
      end
      return true
    end
  end
  return false
end

-- The Intruders only ever get to see wax figures.  Online the other player's
-- turn ends this way here too, after the replay, but quietly.
function TurnEnd(intruders, round)
  if Net.Active() and not intruders and round > 1 then
    quiet = replaying
    SwapDenizens(false)
    quiet = false
  end
end
