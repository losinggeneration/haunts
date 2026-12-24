-- The Intruders win once they have this many charges: one for each Cleanse
-- Point they hold at the end of the Denizens' turn.
ChargesToWin = 10
-- The Denizens win if the Intruders haven't got them by the end of this round.
Dawn = 25
-- The Denizens start with this many points of servitors.  While Bosch lives
-- the house gives him up to ReinforcePoints of his spirits back at the start
-- of each of his turns.  The Golem's servitors are much sturdier, and he's
-- much harder to kill, so he gets none.
ServitorPoints = 10
ReinforcePoints = {Golem = 0, Bosch = 4}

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

  Script.LoadHouse("Lvl_10_Manse_Macabre")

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

  --spawn denizens
  Script.SetVisibility("denizens")



  Script.SaveStore()
  Script.DialogBox("ui/dialog/Lvl10/Lvl_10_Opening_Denizens.json")
  ents = {
    {"Bosch", 1},
    {"Golem", 1},
  }
  Script.SetVisibility("denizens")
  setLosModeToRoomsWithSpawnsMatching("denizens", "Master_.*")
  -- The camera would give away where the computer put its master.
  if Side() ~= "Intruders" then
    Script.FocusPos(Script.GetSpawnPointsMatching("Master_.*")[1].Pos)
  end
  placed = Script.PlaceEntities("Master_.*", ents, 1, 1)
  if placed[1].Name == "Golem" then
    store.MasterName = "Golem"
    store.ServitorEnts = {
      {"Corpse", 1},
      {"Eidolon", 2},
    }
  end
  if placed[1].Name == "Bosch" then
    store.MasterName = "Bosch"
    store.ServitorEnts = {
      {"Angry Shade", 1},
      {"Lost Soul", 1},
    }
  end

  setLosModeToRoomsWithSpawnsMatching("denizens", "Servitors_.*")
  Script.PlaceEntities("Servitors_Start", store.ServitorEnts, 0, ServitorPoints)
  -- The camera would give away where the computer put its master.
  if Side() ~= "Intruders" then
    Script.FocusPos(MasterEnt().Pos)
  end
  store.execs = {}
  store.OpPoints = {}
  i = 1
  for _, spawn in pairs(Script.GetSpawnPointsMatching("Cleanse_Point")) do
    Script.SetWaypoint("Cleanse" .. i, "intruders", spawn.Pos, 3)
    Script.SetWaypoint("CleanseDeni" .. i, "denizens", spawn.Pos, 3)
    store.OpPoints[i] = spawn.Pos
    i = i + 1
  end
  store.OpGoal = ChargesToWin
  store.OpCurrent = 0
end

function RoundStart(intruders, round)
  turn_started = false
  if store.execs == nil then
    store.execs = {}
  end

  -- Online nobody else runs the RoundEnd that gets this side's turn ready.
  -- The Intruders' first turn has one too, the Denizens' doesn't.
  if Net.Active() then
    if intruders then
      intrudersOnRound()
    elseif round > 1 then
      denizensOnRound()
    end
  end

  if round == 1 and intruders then
    --intruder have to do their own setup here.
    ents = {
      {"Collector", 2},
      {"Detective", 2},
      {"Occultist", 2},
      {"Teen", 2},
    }
    
    Script.SetVisibility("intruders")
    setLosModeToRoomsWithSpawnsMatching("intruders", "Intruder.*")
    placed = Script.PlaceEntities("Intruder.*", ents, 1, 6)
  end

  if not intruders and round > 1 then
    Reinforce()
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


function OnMove(ent, path)

  return table.getn(path)
end

function OnAction(intruders, round, exec)

  if store.execs == nil then
    store.execs = {}
  end
  store.execs[table.getn(store.execs) + 1] = exec
  
  if not AnyIntrudersAlive() and store.bIntruderIntroDone then
    Script.Sleep(2)
    GameOver("ui/dialog/Lvl10/Lvl_10_Victory_Denizens.json")
  end

  --so does killing all the denizens
  if not AnyDenizensAlive() then
    Script.Sleep(2)
    GameOver("ui/dialog/Lvl10/Lvl_10_Victory_Intruders.json")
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

  -- Against the computer there is no one to pass to and nothing to replay.
  local humans = store.side == "Humans"
  if humans then
    Script.ShowMainBar(false)
    Script.SetLosMode("intruders", "entities")
    Script.SetLosMode("denizens", "entities")
    if intruders then
      Script.SetVisibility("denizens")
    else
      Script.SetVisibility("intruders")
    end
  end

  if intruders then
    Script.DialogBox("ui/dialog/Lvl10/pass_to_denizens.json")
    denizensOnRound()
  else
    Script.DialogBox("ui/dialog/Lvl10/pass_to_intruders.json")
    intrudersOnRound()
  end

  if humans then
    DoPlayback(store.game, store.execs, intruders)
  end
  store.execs = {}
end

-- The house sends its master more servitors, before the turn is saved so
-- that the other player's replay starts with them.
function Reinforce()
  local master = MasterEnt()
  if not master or master.HpCur <= 0 then
    return
  end
  local value = ServitorPoints
  for _, ent in pairs(Script.GetAllEnts()) do
    for _, servitor in pairs(store.ServitorEnts) do
      if ent.Name == servitor[1] and ent.HpCur > 0 then
        value = value - servitor[2]
      end
    end
  end
  value = math.min(value, ReinforcePoints[store.MasterName])
  if value > 0 then
    Script.SetVisibility("denizens")
    setLosModeToRoomsWithSpawnsMatching("denizens", "Servitors_.*")
    -- The camera would give away where the computer put its master.
    if Side() ~= "Intruders" then
      Script.FocusPos(master.Pos)
    end
    Script.PlaceEntities("Servitors_Start", store.ServitorEnts, 0, value)
    Script.SetLosMode("denizens", "entities")
  end
end

--at start of intruder turn, push the score by the number of occupied op points.
function ScoreOpPoints()
  store.occupiedPoints = 0
  for i = 1, 3, 1 do
    for _, ent in pairs(Script.GetAllEnts()) do
      if ent.Side.Intruder then
        if GetDistanceBetweenPoints(store.OpPoints[i], ent.Pos) <= 3 then
          store.occupiedPoints = store.occupiedPoints + 1
          break
        end
      end
    end
  end
  store.OpCurrent = store.OpCurrent + store.occupiedPoints
end

-- The start of the Denizens' turn, before they see the Intruders' turn.
function denizensOnRound()
  Script.DialogBox("ui/dialog/Lvl10/Lvl_10_Score_Denizens.json", {points=store.occupiedPoints, countdown=(store.OpGoal - store.OpCurrent), dawn=(store.RoundsLeft or Dawn)})
end

-- The start of the Intruders' turn, before they see the Denizens' turn.
function intrudersOnRound()
  if not store.bIntruderIntroDone then
    store.bIntruderIntroDone = true
    Script.DialogBox("ui/dialog/Lvl10/Lvl_10_Opening_Intruders.json")
  end
  Script.DialogBox("ui/dialog/Lvl10/Lvl_10_Score_Intruders.json", {points=store.occupiedPoints, countdown=(store.OpGoal - store.OpCurrent), dawn=(store.RoundsLeft or Dawn)})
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
    if exec.script_setpos then
      doSetPos(exec)
      bDone = true
    end                 
    if exec.script_damage then
      doDamage(exec)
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

function AnyDenizensAlive()
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Side.Denizen and ent.HpCur > 0 then
      return true
    end
  end
  return false  
end

function StoreSpawn(name, spawnPos)
  spawn_exec = {script_spawn=true, name=name, pos=spawnPos}
  store.execs[table.getn(store.execs) + 1] = spawn_exec
  return doSpawn(spawn_exec)
end

function doSpawn(spawnExec)
  return Script.SpawnEntityAtPosition(spawnExec.name, spawnExec.pos)
end

function StoreDespawn(ent)
  despawn_exec = {script_despawn=true, entity=ent}
  store.execs[table.getn(store.execs) + 1] = despawn_exec
  -- Apply it now too, online this client's end state is what both players get.
  deSpawn(despawn_exec)
end

function deSpawn(despawnExec)
  if not despawnExec.entity then
    return
  end
  Script.SetHp(despawnExec.entity, 0)
  Script.PlayAnimations(despawnExec.entity, {"defend", "killed"})
  -- This house has no Dead_People spawn, so they may just die where they are.
  DeadBodyDump = Script.GetSpawnPointsMatching("Dead_People")
  if DeadBodyDump[1] then
    Script.SetPosition(despawnExec.entity, DeadBodyDump[1].Pos)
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

function StoreDamage(ent, amnt)
  if ent.HpCur - amnt <= 0 then
    StoreDespawn(ent)  --this kills them and moves them out of the way right away.
    return
  end
  damage_exec = {script_damage=true, amount=amnt, entity=ent, hpcur=ent.HpCur}
  store.execs[table.getn(store.execs) + 1] = damage_exec
  doDamage(damage_exec)
end

function doDamage(damageExec)
  if not damageExec.entity then
    return
  end
  Script.SetHp(damageExec.entity, damageExec.hpcur - damageExec.amount)
end

function StoreSetPos(ent, pos)
  setPos_exec = {script_setpos=true, entity=ent, newPos=pos}
  store.execs[table.getn(store.execs) + 1] = setPos_exec
  doSetPos(setPos_exec)
end

function doSetPos(setPosExec)
  if not setPosExec.entity then
    return
  end
  Script.SetPosition(setPosExec.entity, setPosExec.newPos)
end

function MasterEnt()
  for _, ent in pairs(Script.GetAllEnts()) do
    if ent.Name == store.MasterName then
      return ent
    end
  end
end

-- Online the other player's turn ends this way here too, after the replay.
function TurnEnd(intruders, round)
  -- Score at the end of the Denizens' turn.
  if not intruders then
    ScoreOpPoints()
    if store.OpCurrent >= store.OpGoal then
      GameOver("ui/dialog/Lvl10/Lvl_10_Victory_Intruders.json")
      return
    end
    if round >= Dawn then
      GameOver("ui/dialog/Lvl10/Lvl_10_Victory_Denizens.json")
      return
    end
    store.RoundsLeft = Dawn - round
  end
end
