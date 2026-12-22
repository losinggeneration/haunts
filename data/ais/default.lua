-- The ai of every unit that doesn't have one of its own.  Each step it does
-- the first of these that it can: attack an enemy in reach, summon once a
-- turn, use an object next to it if it's an intruder, walk to an enemy it
-- can see, walk to one of its side's waypoints, or walk to a door of the room
-- it's in.  Denizens that summon are usually masters, so they don't go for
-- waypoints and leave the objectives to what they summon.

function foes()
  if Me.Side.Denizen then
    return "intruder"
  end
  return "denizen"
end

-- The attacks it can afford right now, in random order.
function attacks()
  local names = {}
  for name, act in pairs(Me.Actions) do
    if (act.Type == "Basic Attack" or act.Type == "Aoe Attack") and act.Ap <= Me.ApCur and act.Ammo ~= 0 then
      table.insert(names, Utils.Rand(table.getn(names) + 1), name)
    end
  end
  return names
end

function attack()
  for _, name in pairs(attacks()) do
    if Me.Actions[name].Type == "Aoe Attack" then
      local pos, hits = Utils.BestAoeAttackPos(name, 0, "enemies only")
      if table.getn(hits) > 0 and Do.AoeAttack(name, pos) then
        return true
      end
    else
      for _, foe in pairs(Utils.NearestNEntities(5, foes())) do
        if Do.BasicAttack(name, foe) then
          return true
        end
      end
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

-- A level marks the Intruders' objectives with waypoints, so they only summon
-- (place beacons and the like) inside one.
function atWaypoint()
  local wps = Utils.Waypoints()
  if not Me.Side.Intruder or table.getn(wps) == 0 then
    return true
  end
  for _, wp in pairs(wps) do
    if Utils.RangedDistBetweenPositions(Me.Pos, wp.Pos) <= math.max(1, wp.Radius) then
      return true
    end
  end
  return false
end

function summon()
  if summoned or not atWaypoint() then
    return false
  end
  for name, act in pairs(Me.Actions) do
    if act.Type == "Summon" and act.Ap <= Me.ApCur and act.Ammo > 0 then
      for r = 1, act.Range do
        for _, pos in pairs(around(Me.Pos, r)) do
          if Do.Summon(name, pos) then
            summoned = true
            return true
          end
        end
      end
    end
  end
  return false
end

function useObject()
  if not Me.Side.Intruder or not Me.Actions["Interact"] or Me.ApCur < Me.Actions["Interact"].Ap then
    return false
  end
  for _, o in pairs(Utils.NearestNEntities(3, "object")) do
    if o.State == "ready" and Do.InteractWithObject(o) then
      return true
    end
  end
  return false
end

-- How close it has to get to hit something.
function reach()
  local r = 1
  for _, name in pairs(attacks()) do
    if Me.Actions[name].Range > r then
      r = Me.Actions[name].Range
    end
  end
  return r
end

function moveTo(points)
  if table.getn(points) == 0 then
    return false
  end
  local ap = Me.ApCur
  Do.Move(points, 1000)
  return Me.ApCur < ap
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

function approach()
  local r = reach()
  for _, foe in pairs(Utils.NearestNEntities(3, foes())) do
    if moveTo(Utils.AllPathablePoints(Me.Pos, foe.Pos, 1, r)) then
      return true
    end
  end
  return false
end

function goToWaypoint()
  if Me.Side.Denizen and summoner() then
    return false
  end
  for _, wp in pairs(Utils.Waypoints()) do
    local r = math.max(1, math.floor(wp.Radius))
    if moveTo(around(wp.Pos, r)) then
      return true
    end
  end
  return false
end

function Think()
  summoned = false
  for i = 1, 10 do
    if not Utils.Exists(Me) or Me.ApCur <= 0 then
      return
    end
    if not (attack() or summon() or useObject() or goToWaypoint() or approach() or Wander()) then
      return
    end
  end
end
