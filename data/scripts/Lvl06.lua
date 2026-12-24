-- After this round the Golem goes to whichever side has drawn it nearer,
-- or if neither has, to the next side to draw it.
Dawn = 30

--****TUTORIAL SECTION****--
function IsStoryMode()
  return true
end

function DoTutorials()
  --We should totally do some tutorials here.
  --It would be super cool.
end
--****END TUTORIAL****--

--****EVENTS****--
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
  Script.PlayMusic("Haunts/Music/Adaptive/Bed 2")
  Script.SetMusicParam("tension_level", 0.1)
  Script.SetVisibility(string.lower(Side()))
end

function Init(data)
  if Net.Active() then
    -- Only the player starting the game runs Init(), and they're the Denizens.
    side_choices = {"Denizens"}
  else
    side_choices = Script.ChooserFromFile("ui/start/versus/side.json")
  end

  Script.LoadHouse("Lvl_06_creature_feature")
  Script.PlayMusic("Haunts/Music/Adaptive/Bed 2")
  Script.SetMusicParam("tension_level", 0.1)     

  store.side = side_choices[1]
  if store.side == "Humans" or Net.Active() then
    Script.BindAi("denizen", "human")
    Script.BindAi("minions", "minions.lua")
    Script.BindAi("intruder", "human")
  else
    -- Online store.side is "Denizens" too, which mustn't rebind the intruders.
    if store.side == "Denizens" then
      Script.BindAi("denizen", "human")
      Script.BindAi("minions", "minions.lua")
      Script.BindAi("intruder", "intruders.lua")
    end
    if store.side == "Intruders" then
      Script.BindAi("denizen", "denizens.lua")
      Script.BindAi("minions", "minions.lua")
      Script.BindAi("intruder", "human")
    end
  end

  --Spawn intro versions of each of the 4 master.
  ent = Script.SpawnEntitySomewhereInSpawnPoints("Subject Orlac", Script.GetSpawnPointsMatching("Vampire_Start"), false)
  Script.SetWaypoint("Vampire", "intruders", ent.Pos, 1)
  Script.SetWaypoint("Vampire2", "denizens", ent.Pos, 1)
  ent = Script.SpawnEntitySomewhereInSpawnPoints("Subject Chosen", Script.GetSpawnPointsMatching("Cult_Leader_Start"), false)
  Script.SetWaypoint("Cult Leader", "intruders", ent.Pos, 1)
  Script.SetWaypoint("Cult Leader2", "denizens", ent.Pos, 1)
  ent = Script.SpawnEntitySomewhereInSpawnPoints("Subject Bosch", Script.GetSpawnPointsMatching("Bosch_Start"), false)
  Script.SetWaypoint("Bosch", "intruders", ent.Pos, 1)
  Script.SetWaypoint("Bosch2", "denizens", ent.Pos, 1)
  ent = Script.SpawnEntitySomewhereInSpawnPoints("Subject Ancient", Script.GetSpawnPointsMatching("Ancient_Start"), false)
  Script.SetWaypoint("Ancient", "intruders", ent.Pos, 1)
  Script.SetWaypoint("Ancient2", "denizens", ent.Pos, 1)
  --Spawn the golem.
  Script.SpawnEntitySomewhereInSpawnPoints("The Golem", Script.GetSpawnPointsMatching("Golem_Start"), false)

  store.bChoiceMode = true
  store.IntruderNames = {"Professor Keith Evans"}
  store.IntruderTypes = {"Intruder"}
  store.IntruderMinions = {}
  store.DenizenNames = {"Sir Wilhem Bohn"}
  store.DenizenTypes = {"Master"}
  store.DenizenMinions = {}

  store.ScoreCounter = 10
end

function intrudersSetup()
  if IsStoryMode() then
    intruder_names = {"Prof. Keith Evans"}
    intruder_spawn = Script.GetSpawnPointsMatching("Intruder_Start")
  end 

  for _, name in pairs(intruder_names) do
    ent = Script.SpawnEntitySomewhereInSpawnPoints(name, intruder_spawn, false)
  end

  -- Choose entry point here.
  Script.SaveStore()
end

function denizensSetup()
  if IsStoryMode() then
    denizen_names = {"Sir Wilhem"}
    denizen_spawn = Script.GetSpawnPointsMatching("Master_Start")
  end 

  for _, name in pairs(denizen_names) do
    ent = Script.SpawnEntitySomewhereInSpawnPoints(name, denizen_spawn, false)
  end

  -- Choose entry point here.
  Script.SaveStore()
end

function RoundStart(intruders, round)
  turn_started = false
  if not store.execs then
    store.execs = {}
  end

  if round == 1 then
    if intruders then
      intrudersSetup() 
      if Net.Active() then
        -- Online there's no pass to the Intruders later to show this with.
        Script.DialogBox("ui/dialog/Lvl06/Lvl_06_Opening_Intruders.json")
      end
    else
      Script.DialogBox("ui/dialog/Lvl06/Lvl_06_Opening_Denizens.json")
      Script.FocusPos(Script.GetSpawnPointsMatching("Master_Start")[1].Pos)
      denizensSetup()
    end
    Script.SetLosMode("intruders", "blind")
    Script.SetLosMode("denizens", "blind")

    if IsStoryMode() then
      DoTutorials()
    end

    store.game = nil  --otherwise every state contains all of the ones before it.
    store.game = Script.SaveGameState()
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

  if store.bChoiceMode then
    ZeroMasterAp()
  else
    RespawnDeadPeople(intruders)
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

function OnMove(ent, path)
  return table.getn(path)
end

function OnAction(intruders, round, exec)
  -- Check for players being dead here
  if store.execs == nil then
    store.execs = {}
  end
  store.execs[table.getn(store.execs) + 1] = exec

  if store.bChoiceMode then
    PickEnt(exec.Ent, false)

    --If this was the last choice
    --Assign the remaining monster to the other team.
    --Start the game
    if table.getn(store.DenizenNames) == 3 or table.getn(store.IntruderNames) == 3 then 
      EndChoicePhase()
    end
  else
    --if a minion gets to the center, there is an explosion and the golem moves
    if EntIsMinion(exec.Ent) then
      if GetDistanceBetweenPoints(exec.Ent.Pos, Script.GetSpawnPointsMatching("Objective")[1].Pos) <= 2 then
        StoreDespawn(exec.Ent)
        --Explode()
        PushGolem(exec.Ent.Side.Intruder)
        --If the golem reaches the doors on either side, the opposing side wins.
        Script.SetAp(exec.Ent, 0)
        if store.ScoreCounter >= 20 or (store.SuddenDeath and store.ScoreCounter > 10) then
          Script.Sleep(2)
          GameOver("ui/dialog/Lvl06/Lvl_06_Victory_Intruders.json")
        end
        if store.ScoreCounter <= 0 or (store.SuddenDeath and store.ScoreCounter < 10) then
          Script.Sleep(2)
          GameOver("ui/dialog/Lvl06/Lvl_06_Victory_Denizens.json")
        end
      end
    end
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

  bSkipOtherChecks = false  --Resets this every round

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
    Script.DialogBox("ui/dialog/Lvl06/pass_to_denizens.json")
    if store.bChoiceMode then

    else             

    end
    denizensOnRound()
  else
    if not bIntruderIntroDone then
      bIntruderIntroDone = true
      Script.DialogBox("ui/dialog/Lvl06/pass_to_intruders.json")
      Script.DialogBox("ui/dialog/Lvl06/Lvl_06_Opening_Intruders.json")
      bSkipOtherChecks = true
    end

    if not bSkipOtherChecks then  --if we haven't showed any of the other start messages, use the generic pass.
      Script.DialogBox("ui/dialog/Lvl06/pass_to_intruders.json")
    end

    intrudersOnRound()
  end

  if humans then
    DoPlayback(store.game, store.execs, intruders)
  end
  store.execs = {}
end

-- The start of the Denizens' turn, before they see the Intruders' turn.
function denizensOnRound()
end

-- The start of the Intruders' turn, before they see the Denizens' turn.
function intrudersOnRound()
  if store.bChoiceMode then

  else
    --the Denizens' team arrives once the choosing is over.
    if not store.bDeniSetupDone then
      store.bDeniSetupDone = true
      RespawnDeadPeople(false)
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
    if exec.script_setPos then
      doSetPos(exec)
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
    if not bDone then
      Script.DoExec(exec)

      --will be used at turn start to try to reselect the last thing they acted with.
      if exec.Ent and exec.Ent.Side == "intruders" then
        LastIntruderEnt = exec.Ent
      end 
      if exec.Ent and exec.Ent.Side == "denizens" then
        LastDenizenEnt = exec.Ent --there's no single master on this board
      end 
    end
  end
end

function EndChoicePhase()
  store.bChoiceMode = false
  if table.getn(store.DenizenNames) < 3 then  --add the last dude to the team with fewer dudes.
    PickEnt(GetEntWithName("Sir Wilhem"), true)
  else
    PickEnt(GetEntWithName("Prof. Keith Evans"), true)
  end
  --Despawn the two dummy dudes.
  StoreDespawn(GetEntWithName("Sir Wilhem"))
  StoreDespawn(GetEntWithName("Prof. Keith Evans"))

  StoreWaypoint("Objective", "intruders", Script.GetSpawnPointsMatching("Objective")[1].Pos, 2, false)
  StoreWaypoint("ObjectiveDen", "denizens", Script.GetSpawnPointsMatching("Objective")[1].Pos, 2, false)

  -- --Spawn the real intruder and master and their teams.
  RespawnDeadPeople(true)
  -- RespawnDeadPeople(false)

  Script.EndPlayerInteraction()

  --Side that didn't just pick will have the first turn.
end

function Explode()
  --!!!!play golem explode animation here 


  for _, ent in pairs(Script.GetAllEnts()) do
    if not EntIsMinion(ent) and not ent.Name == "The Golem" then  --Can remove this if we want the game to be longer...
      if GetDistanceBetweenPoints(ent.Pos, Script.GetSpawnPointsMatching("Objective")[1].Pos) <= 10 then
        if ent.HpCur > 3 then
          --!!!! play got hit animation here
        else
          --!!!! play dead animation here
        end
        Script.SetHp(ent, ent.HpCur - 3)  --  <-- DAMAGE DONE BY EXPLOSION

      end 
    end   
  end
end


function PushGolem(bIntruders)
  golemEnt = GetEntWithName("The Golem")
  newPos = golemEnt.Pos
  newPos.Y = golemEnt.Pos.Y
  if bIntruders then
    newPos.X = golemEnt.Pos.X + 1
    store.ScoreCounter = store.ScoreCounter + 1
  else
    newPos.X = golemEnt.Pos.X - 1
    store.ScoreCounter = store.ScoreCounter - 1
  end
  ClearSpot(newPos)
  StoreSetPos(golemEnt, newPos)
  side3 = {Intruder = bIntruders, Denizen = not bIntruders, Npc = false, Object = false}
  nextEnt = GetEntityWithMostAP(side3)
  Script.SelectEnt(nextEnt)
end

function ZeroMasterAp()
  for _, ent in pairs(Script.GetAllEnts()) do
    -- The Golem has no stats.
    if ent.HpCur and ent.Name ~= "Prof. Keith Evans" and ent.Name ~= "Sir Wilhem" then
      Script.SetAp(ent, 0)
    end  
  end
end

--****END EVENTS****--

--****STORE/DO SECTION****--
function StoreSpawn(entName, spawnPos)
  spawn_exec = {script_spawn=true, name=entName, pos=spawnPos}
  store.execs[table.getn(store.execs) + 1] = spawn_exec
  return doSpawn(spawn_exec)
end

function doSpawn(spawnExec)
   return Script.SpawnEntityAtPosition(spawnExec.name, spawnExec.pos)
end

function StoreSetPos(ent, setPos)
  setpos_exec = {script_setPos=true, entity=ent, pos=setPos}
  store.execs[table.getn(store.execs) + 1] = setpos_exec
  return doSetPos(setpos_exec)
end

function doSetPos(SetPosExec)
  if not SetPosExec.entity then  --a replayed entity might not exist here.
    return
  end
   return Script.SetPosition(SetPosExec.entity, SetPosExec.pos)
end

function StoreDespawn(ent)
  despawn_exec = {script_despawn=true, entity=ent}
  store.execs[table.getn(store.execs) + 1] = despawn_exec
  deSpawn(despawn_exec)
end

function deSpawn(despawnExec)
  if not despawnExec.entity then  --a replayed entity might not exist here.
    return
  end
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
--****END STORE/DO****--


--****UTILS SECTION ****--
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

function PickEnt(ent, bForce)
  checkEnt = GetEntWithName("Subject Bosch")
  if not store.sel1 then
    if GetDistanceBetweenEnts(ent, checkEnt) <= 2 or bForce then
      --They selected this ent.
      if ent.Side.Intruder then
        store.IntruderNames[table.getn(store.IntruderNames) + 1] = "Codename: Bosch"
        store.IntruderTypes[table.getn(store.IntruderTypes) + 1] = "Bosch"
        store.IntruderMinions[table.getn(store.IntruderMinions) + 1] = "Wraith for Evans"
      else
        store.DenizenNames[table.getn(store.DenizenNames) + 1] = "Subject Bosch"
        store.DenizenTypes[table.getn(store.DenizenTypes) + 1] = "Bosch"
        store.DenizenMinions[table.getn(store.DenizenMinions) + 1] = "Wraith for Bohn"        
      end
      StoreWaypoint("Bosch", "", "", "", true)
      StoreWaypoint("Bosch2", "", "", "", true)
      StoreDespawn(checkEnt)
      store.sel1 = true
      Script.SetAp(ent, 0)
    end
  end

  checkEnt = GetEntWithName("Subject Orlac")
  if not store.sel2 then
    if GetDistanceBetweenEnts(ent, checkEnt) <= 2 or bForce then
      --They selected this ent.
      if ent.Side.Intruder then
        store.IntruderNames[table.getn(store.IntruderNames) + 1] = "Codename: Orlac"
        store.IntruderTypes[table.getn(store.IntruderTypes) + 1] = "Vampire"
        store.IntruderMinions[table.getn(store.IntruderMinions) + 1] = "Shade for Evans"
      else
        -- NEW THING
        store.DenizenNames[table.getn(store.DenizenNames) + 1] = "Subject Orlac"
        store.DenizenTypes[table.getn(store.DenizenTypes) + 1] = "Vampire"
        store.DenizenMinions[table.getn(store.DenizenMinions) + 1] = "Shade for Bohn"
      end
      StoreWaypoint("Vampire", "", "", "", true)
      StoreWaypoint("Vampire2", "", "", "", true)
      StoreDespawn(checkEnt)
      store.sel2 = true
      Script.SetAp(ent, 0)
    end
  end

  checkEnt = GetEntWithName("Subject Ancient")
  if not store.sel3 then
    if GetDistanceBetweenEnts(ent, checkEnt) <= 2 or bForce then
      --They selected this ent.
      if ent.Side.Intruder then
        store.IntruderNames[table.getn(store.IntruderNames) + 1] = "Codename: Ancient"
        store.IntruderTypes[table.getn(store.IntruderTypes) + 1] = "Ancient"
        store.IntruderMinions[table.getn(store.IntruderMinions) + 1] = "Corpse for Evans"
      else
        store.DenizenNames[table.getn(store.DenizenNames) + 1] = "Subject Ancient"
        store.DenizenTypes[table.getn(store.DenizenTypes) + 1] = "Ancient"
        store.DenizenMinions[table.getn(store.DenizenMinions) + 1] = "Corpse for Bohn"
      end
      StoreWaypoint("Ancient", "", "", "", true)
      StoreWaypoint("Ancient2", "", "", "", true)
      StoreDespawn(checkEnt)
      store.sel3 = true
      Script.SetAp(ent, 0)
    end
  end

  checkEnt = GetEntWithName("Subject Chosen")
  if not store.sel4 then
    if GetDistanceBetweenEnts(ent, checkEnt) <= 2 or bForce then
      --They selected this ent.
      if ent.Side.Intruder then
        store.IntruderNames[table.getn(store.IntruderNames) + 1] = "Codename: Chosen"
        store.IntruderTypes[table.getn(store.IntruderTypes) + 1] = "Cult_Leader"
        store.IntruderMinions[table.getn(store.IntruderMinions) + 1] = "Cultist for Evans"
      else
        store.DenizenNames[table.getn(store.DenizenNames) + 1] = "Subject Chosen"
        store.DenizenTypes[table.getn(store.DenizenTypes) + 1] = "Cult_Leader"
        store.DenizenMinions[table.getn(store.DenizenMinions) + 1] = "Cultist for Bohn"
      end
      StoreWaypoint("Cult Leader", "", "", "", true)
      StoreWaypoint("Cult Leader2", "", "", "", true)
      StoreDespawn(checkEnt)
      store.sel4 = true
      Script.SetAp(ent, 0)
    end
  end  
end

function RespawnDeadPeople(intruders)
  if intruders then
    for i = 1, 3, 1 do
      ent = GetEntWithName(store.IntruderNames[i])
      if not ent then            
        ent = StoreSpawn(store.IntruderNames[i], Script.GetSpawnPointsMatching(store.IntruderTypes[i] .. "_Spawn")[1].Pos)
        Script.SetAp(ent, 0) --death means you lose a turn.
      else
        if ent.HpCur <= 0 then
          ent = StoreSpawn(store.IntruderNames[i], Script.GetSpawnPointsMatching(store.IntruderTypes[i] .. "_Spawn")[1].Pos)
          Script.SetAp(ent, 0) --death means you lose a turn.
        end
      end

    end
  else
    for i = 1, 3, 1 do
      ent = GetEntWithName(store.DenizenNames[i])
      if not ent then  
        ent = StoreSpawn(store.DenizenNames[i], Script.GetSpawnPointsMatching(store.DenizenTypes[i] .. "_Spawn")[1].Pos)
        Script.SetAp(ent, 0)
      else
        if ent.HpCur <= 0 then
          ent = StoreSpawn(store.DenizenNames[i], Script.GetSpawnPointsMatching(store.DenizenTypes[i] .. "_Spawn")[1].Pos)
          Script.SetAp(ent, 0) --death means you lose a turn.
        end
      end
    end
  end
end

function EntIsMinion(ent)
  for i = 1, 3, 1 do
    if ent.Name == store.IntruderNames[i] or ent.Name == store.DenizenNames[i] then
      return false
    end  
  end
  return true
end

function ClearSpot(pos)
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Pos.X == pos.X and ent.Pos.Y == pos.Y then
      StoreDespawn(ent)
    end
  end
end

function pointIsInSpawn(pos, sp)
   return pos.X >= sp.Pos.X and pos.X < sp.Pos.X + sp.Dims.Dx and pos.Y >= sp.Pos.Y and pos.Y < sp.Pos.Y + sp.Dims.Dy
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

--****END UTILS****--

-- Online the other player's turn ends this way here too, after the replay.
function TurnEnd(intruders, round)
  -- After the Intruders' turn both sides have had as many turns.
  if intruders and round >= Dawn and not store.bChoiceMode then
    if store.ScoreCounter > 10 then
      GameOver("ui/dialog/Lvl06/Lvl_06_Victory_Intruders.json")
      return
    end
    if store.ScoreCounter < 10 then
      GameOver("ui/dialog/Lvl06/Lvl_06_Victory_Denizens.json")
      return
    end
    store.SuddenDeath = true
  end
end
