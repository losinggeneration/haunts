-- The ai of every unit that doesn't have one of its own.  Each step it scores
-- what it could do with the ap it has left and does the best of it: hurt an
-- enemy (walking into range first if it has to), heal or buff an ally, summon,
-- use an object, or head for one of its side's waypoints, which is where a
-- level puts each side's objectives.  A unit standing in a waypoint holds it.
-- When there's nothing else to do the engine has it explore.
--
-- Intruders put their objectives first and only fight what's close, denizens
-- go after every intruder they can see.  Denizens that summon stay back and
-- let what they summon fight.  It only knows what its side can see, and now
-- and then it settles for its second best option, so it can be beaten.

Mistakes = 15 -- percent

function foes()
  if Me.Side.Denizen then
    return "intruder"
  end
  return "denizen"
end

function friends()
  if Me.Side.Denizen then
    return "denizen"
  end
  return "intruder"
end

-- An attack hits when strength + d10 is at least the target's ego or corpus,
-- depending on its kind.
local egoKinds = {Panic = true, Terror = true, AP = true, Attack = true, Corpus = true, Ego = true, Sight = true}

function chance(act, target)
  local def = target.Corpus
  if egoKinds[act.Kind] then
    def = target.Ego
  end
  if not def then
    return 0
  end
  return math.max(0, math.min(10, 11 - (def - act.Strength))) / 10
end

local heals = {["First Aid"] = true, Restore = true}

-- What an attack is for: "hurt" an enemy, "heal" or "buff" an ally.  Actions
-- that a level gives its own meaning to, like handing over an antidote or
-- starting a ritual, are nil and left to the level's script.
function purpose(act)
  if act.Type ~= "Basic Attack" and act.Type ~= "Aoe Attack" then
    return nil
  end
  if act.Strength >= 30 or act.Ap > Me.ApMax or act.Ammo == 0 then
    return nil
  end
  local conds = act.Conditions or {}
  local buffs, heal = 0, false
  for _, c in pairs(conds) do
    if heals[c] then
      heal = true
    elseif string.find(c, "%+") then
      buffs = buffs + 1
    end
  end
  if act.Type == "Aoe Attack" then
    if act.Damage > 0 or (table.getn(conds) > 0 and buffs == 0) then
      return "hurt"
    end
    return nil
  end
  if act.Enemies then
    if act.Damage > 0 or table.getn(conds) > 0 then
      return "hurt"
    end
    return nil
  end
  if heal then
    return "heal"
  end
  if buffs > 0 and buffs == table.getn(conds) then
    return "buff"
  end
  return nil
end

-- What hitting target with act is worth: the damage it does, more for a kill
-- or a master, and a bit for each condition the target doesn't have yet.
function hurtValue(act, target)
  local hp = target.HpCur
  if not hp or hp <= 0 then
    return 0
  end
  local p = chance(act, target)
  if p < 0.2 then
    return 0
  end
  local v = math.min(act.Damage, hp)
  if act.Damage >= hp then
    v = v + 4
  end
  for _, c in pairs(act.Conditions or {}) do
    if not target.Conditions[c] then
      v = v + 1.5
    end
  end
  if Masters[target.id] then
    v = v * 1.5
  end
  return p * v
end

function helpValue(act, why, target)
  if not target.HpCur or target.HpCur <= 0 then
    return 0
  end
  local v = 0
  if why == "heal" then
    if target.HpCur < 0.7 * target.HpMax then
      v = math.min(5, target.HpMax - target.HpCur)
    end
  elseif InCombat then
    for _, c in pairs(act.Conditions) do
      if not target.Conditions[c] then
        v = v + 1.5
      end
    end
  end
  return chance(act, target) * v
end

-- How far it is to walk before act reaches target.
function walk(act, target)
  local d = Utils.RangedDistBetweenEntities(Me, target)
  if not d then
    d = Utils.RangedDistBetweenPositions(Me.Pos, target.Pos)
  end
  return math.max(0, d - act.Range)
end

-- Use a basic attack on target, walking into range first while keeping
-- enough ap for the attack.  If it can't get there this turn it just closes
-- in.
function use(name, target)
  local act = Me.Actions[name]
  local ap = Me.ApCur
  if walk(act, target) == 0 then
    if act.Ap > ap then
      return false
    end
    if Do.BasicAttack(name, target) then
      return true
    end
  end
  local points = Utils.AllPathablePoints(Me.Pos, target.Pos, 1, act.Range)
  if table.getn(points) == 0 then
    -- That only walks through what its side can see right now, Do.Move
    -- finds a way through the rest of the house too.
    points = within(target.Pos, act.Range)
  end
  if Me.ApCur > act.Ap then
    Do.Move(points, Me.ApCur - act.Ap)
  end
  if not Utils.Exists(Me) then
    return true
  end
  if Utils.Exists(target) and Do.BasicAttack(name, target) then
    return true
  end
  if Me.ApCur == ap then
    Do.Move(points, 1000)
  end
  return not Utils.Exists(Me) or Me.ApCur < ap
end

-- Everything it could do to or for the units its side can see, each with a
-- score per ap and a function that does it.  walkMax is how far it's willing
-- to walk to do it.
function options(walkMax)
  local list = {}
  local enemies = Utils.NearestNEntities(8, foes())
  local allies = Utils.NearestNEntities(8, friends())
  for name, act in pairs(Me.Actions) do
    local why = purpose(act)
    if why == "hurt" and act.Type == "Aoe Attack" then
      local pos, hits = Utils.BestAoeAttackPos(name, 0, "enemies only")
      local v = 0
      for _, t in pairs(hits or {}) do
        v = v + hurtValue(act, t)
      end
      if pos and v > 0 then
        table.insert(list, {v / act.Ap, function() return Do.AoeAttack(name, pos) end})
      end
    elseif why then
      local targets, value = enemies, hurtValue
      if why ~= "hurt" then
        targets = allies
        value = function(a, t) return helpValue(a, why, t) end
      end
      for _, t in pairs(targets) do
        local v = value(act, t)
        local w = walk(act, t)
        if v > 0 and w <= walkMax then
          local cost = act.Ap + w
          if cost > Me.ApCur then
            -- Not this turn, but getting closer is still worth something.
            v = v / 2
          end
          table.insert(list, {v / cost, function() return use(name, t) end})
        end
      end
    end
  end
  table.sort(list, function(a, b) return a[1] > b[1] end)
  return list
end

-- Does the best option, or now and then the second best if it's close.
function best(walkMax)
  local list = options(walkMax)
  if table.getn(list) > 1 and list[2][1] >= list[1][1] / 2 and Utils.Rand(100) <= Mistakes then
    table.insert(list, 1, table.remove(list, 2))
  end
  for _, o in pairs(list) do
    if o[2]() then
      return true
    end
  end
  return false
end

function summoner()
  for _, act in pairs(Me.Actions) do
    if act.Type == "Summon" then
      return true
    end
  end
  return false
end

function around(pos, radius)
  local points = {}
  for dx = -radius, radius do
    for dy = -radius, radius do
      if dx ~= 0 or dy ~= 0 then
        table.insert(points, {X = pos.X + dx, Y = pos.Y + dy})
      end
    end
  end
  return points
end

function dist(a, b)
  return Utils.RangedDistBetweenPositions(a, b)
end

function within(pos, radius)
  local points = {}
  for _, p in pairs(around(pos, radius)) do
    if dist(p, pos) <= radius then
      table.insert(points, p)
    end
  end
  return points
end

-- Level scripts check waypoints by walking distance, so this does too.
function inside(pos, wp)
  return math.abs(pos.X - wp.Pos.X) + math.abs(pos.Y - wp.Pos.Y) <= math.max(1, wp.Radius)
end

-- The waypoint to make for: the first one that no other unit of its side is
-- standing in yet, so they spread out over the objectives.  Levels make their
-- waypoints in order of importance, so the first ones come first.
function waypoint()
  local allies = Utils.NearestNEntities(8, friends())
  local wps = Utils.Waypoints()
  for _, wp in ipairs(wps) do
    -- When two are in one, the one with the lower id stays.
    local mine, taken = inside(Me.Pos, wp), false
    for _, a in pairs(allies) do
      if a.id ~= Me.id and inside(a.Pos, wp) and (not mine or a.id < Me.id) then
        taken = true
      end
    end
    if not taken then
      return wp
    end
  end
  return wps[1]
end

function atWaypoint()
  for _, wp in pairs(Utils.Waypoints()) do
    if inside(Me.Pos, wp) then
      return true
    end
  end
  return false
end

-- Summons once a turn, as close to the enemy as it can.  Intruders only
-- summon (place beacons and the like) inside one of their waypoints.
function summon()
  if summoned or (Me.Side.Intruder and not atWaypoint()) then
    return false
  end
  local foe = Utils.NearestNEntities(1, foes())[1]
  for name, act in pairs(Me.Actions) do
    if act.Type == "Summon" and act.Ap <= Me.ApCur and act.Ammo > 0 then
      local points = {}
      for r = 1, act.Range do
        for _, pos in pairs(around(Me.Pos, r)) do
          table.insert(points, pos)
        end
      end
      if foe then
        table.sort(points, function(a, b) return dist(a, foe.Pos) < dist(b, foe.Pos) end)
      end
      for _, pos in pairs(points) do
        if Do.Summon(name, pos) then
          summoned = true
          return true
        end
      end
    end
  end
  return false
end

-- Objects it already used: some stay ready afterwards, and it would use them
-- again and again.
local used = {}

function useObject()
  if not Me.Side.Intruder or not Me.Actions["Interact"] or Me.ApCur < Me.Actions["Interact"].Ap then
    return false
  end
  for _, o in pairs(Utils.NearestNEntities(3, "object")) do
    if o.State == "ready" and not used[o.id] and Do.InteractWithObject(o) then
      used[o.id] = true
      return true
    end
  end
  return false
end

function moveTo(points)
  if table.getn(points) == 0 then
    return false
  end
  local ap = Me.ApCur
  Do.Move(points, 1000)
  return not Utils.Exists(Me) or Me.ApCur < ap
end

-- Heads for a waypoint, or holds the one it's in.
function objective()
  local wp = waypoint()
  if not wp then
    return false
  end
  if inside(Me.Pos, wp) then
    Hold = true
    return false
  end
  local points = {}
  for _, p in pairs(around(wp.Pos, math.max(1, math.floor(wp.Radius)))) do
    if inside(p, wp) then
      table.insert(points, p)
    end
  end
  return moveTo(points)
end

-- What the rest needs to know at the start of a turn.
function prepare()
  summoned = false
  Hold = false
  Masters = {}
  for _, m in pairs(Utils.NearestNEntities(8, "master")) do
    Masters[m.id] = true
  end
  InCombat = table.getn(Utils.NearestNEntities(1, foes())) > 0
end

function Think()
  prepare()
  -- A master with nothing left to hide behind has to fight itself.
  local master = Me.Side.Denizen and summoner() and table.getn(Utils.NearestNEntities(2, friends())) > 1
  for i = 1, 20 do
    if not Utils.Exists(Me) or Me.ApCur <= 0 then
      return
    end
    local acted
    if master then
      -- Stays back while anything it summoned does the fighting.
      acted = summon() or best(1)
      if not acted and InCombat then
        Hold = true
      end
    elseif Me.Side.Intruder then
      acted = best(2) or summon() or useObject() or objective() or (not Hold and best(1000))
    else
      acted = best(1000) or summon() or objective()
    end
    if not acted then
      return
    end
  end
end
