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
  Script.PlayMusic("Haunts/Music/Adaptive/Bed 1")
  Script.SetMusicParam("tension_level", store.tension or 0.2)
  Script.SetVisibility(string.lower(Side()))
end

function Init(data)
  if Net.Active() then
    -- Only the player starting the game runs Init(), and they're the Denizens.
    side_choices = {"Denizens"}
  else
    side_choices = Script.ChooserFromFile("ui/start/versus/side.json")
  end

  Script.LoadHouse("Lvl_05_museum")  
  Script.PlayMusic("Haunts/Music/Adaptive/Bed 1")
  Script.SetMusicParam("tension_level", 0.2)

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

  store.ActivatedObjectives = {}
  -- Ten of the museum's artifacts, picked at random, are the ones Ses-kalla
  -- is after.
  store.ObjectivePos = {}
  local spawns = Script.GetSpawnPointsMatching("Artifact")
  for i = 1, math.min(10, table.getn(spawns)) do
    local j = Script.Rand(table.getn(spawns))
    store.ObjectivePos[i] = spawns[j].Pos
    Script.SetWaypoint("Objective" .. i, "denizens", spawns[j].Pos, 1)
    table.remove(spawns, j)
  end

  store.ObjectivesAcquired = 1
  store.bSummoning = false
end

function intrudersSetup()

  if IsStoryMode() then
    intruder_names = {"Christopher Matthias", "Cora Phinneas", "Sonico Mono"}
    intruder_spawn = Script.GetSpawnPointsMatching("Intruder_Start")
  end 

  for _, name in pairs(intruder_names) do
    ent = Script.SpawnEntitySomewhereInSpawnPoints(name, intruder_spawn, false)
    if ent then
      Script.BindAi(ent, "ch05/security.lua")
    end
  end

  -- Choose entry point here.
  Script.SaveStore()
end

function denizensSetup()
  if IsStoryMode() then
    denizen_names = {"Alexander Tostowaryk", "James MacLeod", "Danielle Marricotte", "Nelle Anders"}
    denizen_spawn = Script.GetSpawnPointsMatching("Denizen_Start")
  end 

  choice = Script.DialogBox("ui/dialog/Lvl05/Lvl_05_Master_Choice_Denizens.json")

  i = 1
  for _, name in pairs(denizen_names) do
    ent = Script.SpawnEntitySomewhereInSpawnPoints(name, denizen_spawn, false)
    if ent then
      Script.BindAi(ent, "ch05/patron.lua")
    end
    if ent and tonumber(choice[1]) == i then
      store.MasterName = ent.Name
    end
    i = i + 1
  end

  -- Choose entry point here.
  Script.SaveStore()
end

function RoundStart(intruders, round)
  turn_started = false
  if round == 1 then
    if intruders then
      intrudersSetup() 
      if Net.Active() then
        -- Online there's no pass to the Intruders later to show this with.
        Script.DialogBox("ui/dialog/Lvl05/Lvl_05_Opening_Intruders.json")
      end
    else
      Script.DialogBox("ui/dialog/Lvl05/Lvl_05_Opening_Denizens.json")
      Script.FocusPos(Script.GetSpawnPointsMatching("Denizen_Start")[1].Pos)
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
    end
  end

  if intruders and store.bDenizenMasterFoundObLastTurn then
    store.bDenizenMasterFoundObLastTurn = false
    Script.SetMusicParam("tension_level", 0.5)
    Script.DialogBox("ui/dialog/Lvl05/Lvl_05_Artifact_Found_Intruders.json")
  end

  CheckMasterDead()

  if not intruders and not store.bSummoning then
    Script.SetAp(GetMasterEnt(), 30)
    -- Where everyone starts the turn, to see who moved too far.
    store.TurnStart = {}
    for _, ent in pairs(Patrons()) do
      store.TurnStart[ent.Name] = {X = ent.Pos.X, Y = ent.Pos.Y}
    end
  end

  if store.bSummoning and not intruders then
    --the deni master is locked in place (MasterEnt will have been replaced with the real master)
    Script.SetAp(GetMasterEnt(), 0)
    Script.SetWaypoint("Master", "intruders", GetMasterEnt().Pos, 1)
  end

  store.game = nil  --otherwise every state contains all of the ones before it.
  store.game = Script.SaveGameState()

  side = {Intruder = intruders, Denizen = not intruders, Npc = false, Object = false}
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

-- What this level does to ent when its side's turn starts, beyond what always
-- happens.  Online the other player's turns get checked against it.
function TurnStart(ent)
  if ent.Side.Denizen and ent.Name == store.MasterName then
    return {Ap = 30}
  end
end

function GetMasterEnt()
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Name == store.MasterName then
      return ent
    end
  end
end

--The intruders win if anything at all kills the real master, not just an attack on him.
function CheckMasterDead()
  if store.bSummoning then
    master = GetMasterEnt()
    if not master or master.HpCur <= 0 then
      Script.Sleep(2)
      GameOver("ui/dialog/Lvl05/Lvl_05_Victory_Intruders.json")
    end
  end
end

function StartSummon()
  --Try to spawn a zombie around the master for each artifact he found
  store.bSummoning = true

  --replace the master ent with the real master.
  posToUse = GetMasterEnt().Pos

  --Get rid of the other 
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Side.Denizen then
      StoreDespawn(ent)
    end 
  end 

  StoreSpawn("Ancient One", posToUse)
  store.MasterName = "Ancient One"
  Script.SelectEnt(GetMasterEnt())

  -- A tomb guardian for each artifact, somewhere he can see close by.
  local spots = {}
  for _, pos in pairs(Script.GetLos(GetMasterEnt())) do
    if GetDistanceBetweenPoints(pos, posToUse) <= 6 then
      table.insert(spots, pos)
    end
  end
  local raised, tries = 0, 0
  while raised < store.ObjectivesAcquired and tries < 100 and table.getn(spots) > 0 do
    tries = tries + 1
    ent = StoreSpawn("Corpse", spots[Script.Rand(table.getn(spots))])
    if ent and ent.HpCur > 0 then
      Script.SetAp(ent, 0)
      raised = raised + 1
    end
  end

  store.nTurnsRemaining = math.max(2, 8 - store.ObjectivesAcquired)

  --deactivate all the remaining waypoints
  for i = 1, 10, 1 do
    if not store.ActivatedObjectives[i] then
      StoreWaypoint("Objective" .. i, "", "", "", true)
    end
  end
  Script.SetMusicParam("tension_level", 0.9)
  -- If the Intruders started it they're the ones playing, and the Denizens
  -- hear about it when their turn starts.
  if not store.bMasterAttacked then
    Script.DialogBox("ui/dialog/Lvl05/Lvl_05_Summon_Started_Denizens.json")
  end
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

  CheckMasterDead()

  if  exec.Ent.Name == GetMasterEnt().Name then
    IndexTriggered = IsNextToActiveWaypoint(exec.Ent)
    if IndexTriggered then
      store.ActivatedObjectives[IndexTriggered] = true
      StoreWaypoint("Objective" .. IndexTriggered, "", "", "", true)
      SuspectNear(store.ObjectivePos[IndexTriggered])
      store.ObjectivesAcquired = store.ObjectivesAcquired + 1
      store.bDenizenMasterFoundObLastTurn = true
      Script.DialogBox("ui/dialog/Lvl05/Lvl_05_Artifact_Found_Denizens.json")
    end
  end 

  if exec.Action.Name == "Start Summon" then
    StartSummon()
  end

  if exec.Ent.Side.Intruder and exec.Target then
    if exec.Target.Side.Denizen and not (exec.Target.Name == store.MasterName) and not store.bSummoning then
      --the intruders attacked a decoy.  The attacking intruder is removed from the game
      Script.DialogBox("ui/dialog/Lvl05/Lvl_05_Attacked_Wrong_Entity_Intruders.json")
      StoreDespawn(exec.Ent)
      -- At least everyone knows that one's innocent now.
      if store.Suspects then
        store.Suspects[exec.Target.Name] = nil
        ApplySuspects()
      end
    end

    --if the intruders attack the denizen master, the summon starts immediately
    if exec.Target.Side.Denizen and (exec.Target.Name == store.MasterName) and not store.bSummoning then
      Script.DialogBox("ui/dialog/Lvl05/Lvl_05_Master_Attacked_Intruders.json")
      store.bMasterAttacked = true
      StartSummon()
    end    

    if exec.Target.Name == store.MasterName and store.bSummoning then
      if exec.Target.HpCur <= 0 then
        Script.Sleep(2)
        GameOver("ui/dialog/Lvl05/Lvl_05_Victory_Intruders.json")
      end
    end
  end

  --an aoe attack has no target, but if it killed the master then the summon starts too.
  if not store.bSummoning and GetMasterEnt().HpCur <= 0 then
    Script.DialogBox("ui/dialog/Lvl05/Lvl_05_Master_Attacked_Intruders.json")
    store.bMasterAttacked = true
    StartSummon()
  end
  CheckMasterDead()

  if not AnyIntrudersAlive() then
    Script.Sleep(2)
    GameOver("ui/dialog/Lvl05/Lvl_05_Victory_Denizens.json")
  end

  --after any action, if this ent's Ap is 0, we can select the next ent for them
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
 
-- The index of the artifact ent is close enough to steal, or false.
function IsNextToActiveWaypoint(ent)
  for i, pos in pairs(store.ObjectivePos) do
    if not store.ActivatedObjectives[i] and GetDistanceBetweenPoints(ent.Pos, pos) <= 2 then
      return i
    end
  end
  return false
end

-- Security watches for the two things the Intruders' briefing tells them
-- to: the patrons near an artifact when it went missing, and one who crossed
-- more of the museum in a turn than a patron can.  store.Suspects is
-- who that still points to.  They wear the Suspicious condition so both
-- players can see it, or Prime Suspect once there's only one.
SuspectRadius = 6

function Patrons()
  local list = {}
  if store.bSummoning then
    return list
  end
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Side.Denizen and ent.HpCur and ent.HpCur > 0 then
      table.insert(list, ent)
    end
  end
  return list
end

function ApplySuspects()
  local n = 0
  for _ in pairs(store.Suspects or {}) do
    n = n + 1
  end
  for _, ent in pairs(Patrons()) do
    local suspect = store.Suspects ~= nil and store.Suspects[ent.Name] == true
    SetCondition(ent, "Suspicious", suspect and n > 1)
    SetCondition(ent, "Prime Suspect", suspect and n == 1)
  end
end

-- The other player's replay only knows about the change from the execs.
function SetCondition(ent, name, on)
  if (ent.Conditions[name] == true) ~= on then
    Script.SetCondition(ent, name, on)
    store.execs[table.getn(store.execs) + 1] = {script_condition = true, entity = ent, name = name, add = on}
  end
end

-- An artifact at pos was just stolen.
function SuspectNear(pos)
  local suspects = {}
  for _, ent in pairs(Patrons()) do
    if GetDistanceBetweenPoints(ent.Pos, pos) <= SuspectRadius then
      suspects[ent.Name] = true
    end
  end
  store.Suspects = suspects
  ApplySuspects()
end

-- A patron has 8 ap and a step costs 1, diagonals too.
function SuspectFast()
  for _, ent in pairs(Patrons()) do
    local p = (store.TurnStart or {})[ent.Name]
    if p and math.max(math.abs(ent.Pos.X - p.X), math.abs(ent.Pos.Y - p.Y)) > 8 then
      store.Suspects = {[ent.Name] = true}
    end
  end
  ApplySuspects()
end

function RoundEnd(intruders, round)
  TurnEnd(intruders, round)
  if store.victory then
    return
  end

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
    Script.DialogBox("ui/dialog/Lvl05/pass_to_denizens.json")
    denizensOnRound()
  else
    Script.DialogBox("ui/dialog/Lvl05/pass_to_intruders.json")
    if not bIntruderIntroDone then
      bIntruderIntroDone = true
      Script.DialogBox("ui/dialog/Lvl05/Lvl_05_Opening_Intruders.json")
    end
    intrudersOnRound()
  end

  if humans then
    DoPlayback(store.game, store.execs, intruders)
    -- The replay started from before anyone was suspected.
    ApplySuspects()
  end
  store.execs = {}
  if not intruders then 
    ZeroDenizenAp()  --Always set all deni AP = 0 to protect the master.
  end
end

-- The start of the Denizens' turn, before they see the Intruders' turn.
function denizensOnRound()
  if store.bMasterAttacked then
    store.bMasterAttacked = false --keep us from showing this more than once.
    Script.DialogBox("ui/dialog/Lvl05/Lvl_05_Master_Attacked_Denizens.json")
  end
  if store.bSummoning then
    Script.DialogBox("ui/dialog/Lvl05/Lvl_05_Turns_Remaining_Denizens.json", {turns=store.nTurnsRemaining})
  end
end

-- The start of the Intruders' turn, before they see the Denizens' turn.
function intrudersOnRound()
  if store.bSummoning then
    --tell the intruders how many turns they have, counting this one.
    if store.nTurnsRemaining <= 1 then
      Script.DialogBox("ui/dialog/Lvl05/Lvl_05_Last_Turn_Intruders.json")
    else
      Script.DialogBox("ui/dialog/Lvl05/Lvl_05_Turns_Remaining_Intruders.json", {turns=store.nTurnsRemaining})
    end
    store.nTurnsRemaining = store.nTurnsRemaining - 1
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
    if exec.script_waypoint then
      doWaypoint(exec)
      bDone = true
    end             
    if exec.script_condition then
      Script.SetCondition(exec.entity, exec.name, exec.add)
      bDone = true
    end
    if not bDone then
      Script.DoExec(exec)

      --will be used at turn start to try to reselect the last thing they acted with.
      if exec.Ent and exec.Ent.Side == "intruders" then
        LastIntruderEnt = exec.Ent
      end 
      if exec.Ent and exec.Ent.Side == "denizens" then
        LastDenizenEnt = GetMasterEnt() --always the master on this board
      end 
    end
  end
end

function ZeroDenizenAp()
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Side.Denizen then
      Script.SetAp(ent, 0)
    end
  end 
end

function AnyIntrudersAlive()
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Side.Intruder and ent.HpCur > 0 then
      return true
    end
  end
  return false  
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

function StoreSpawn(entName, spawnPos)
  spawn_exec = {script_spawn=true, name=entName, pos=spawnPos}
  store.execs[table.getn(store.execs) + 1] = spawn_exec
  return doSpawn(spawn_exec)
end

function doSpawn(spawnExec)
  return Script.SpawnEntityAtPosition(spawnExec.name, spawnExec.pos)
end

function StoreDespawn(ent)
  despawn_exec = {script_despawn=true, entity=ent}
  store.execs[table.getn(store.execs) + 1] = despawn_exec
  deSpawn(despawn_exec)
end

-- Everyone goes out of the way, so the master's spot is free for the Ancient
-- One.  This can't depend on who the master is, which changes before a replay.
function deSpawn(despawnExec)
  Script.SetHp(despawnExec.entity, 0)
  Script.PlayAnimations(despawnExec.entity, {"defend", "killed"})
  DeadBodyDump = Script.GetSpawnPointsMatching("Dead_People")
  Script.SetPosition(despawnExec.entity, DeadBodyDump[1].Pos)
end

function StoreWaypoint(wpname, wpside, wppos, wpradius, wpremove)
  waypoint_exec = {script_waypoint=true, name=wpname, side=wpside, pos=wppos, radius=wpradius, remove=wpremove}
  store.execs[table.getn(store.execs) + 1] = waypoint_exec
  doWaypoint(waypoint_exec)
end

function doWaypoint(waypointExec)
  if waypointExec.remove then
    return Script.RemoveWaypoint(waypointExec.name)
  else
    return Script.SetWaypoint(waypointExec.name, waypointExec.side, waypointExec.pos, waypointExec.radius)
  end
end

-- Online the other player's turn ends this way here too, after the replay.
function TurnEnd(intruders, round)
  -- The ritual is complete once the Intruders have had their last turn.
  if intruders and store.bSummoning and store.nTurnsRemaining <= 0 then
    GameOver("ui/dialog/Lvl05/Lvl_05_Victory_Denizens.json")
    return
  end

  if not intruders and round > 1 then
    SuspectFast()
  end

  if Net.Active() and not intruders then
    ZeroDenizenAp()  --Always set all deni AP = 0 to protect the master.
  end
end
