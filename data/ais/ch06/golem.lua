include("ais/default.lua")

-- Level 6 is a tug of war over the Golem: a minion that reaches the middle of
-- the house draws it a step toward its own side (see Lvl06.lua).  So the
-- minions run for the middle, the subjects summon more of them as near it as
-- they can, and Bohn and Evans fight there.  Before the choosing is over the
-- only waypoints are the subjects still to be chosen.

function middle()
  for _, wp in pairs(Utils.Waypoints()) do
    if wp.Name == "Objective" or wp.Name == "ObjectiveDen" then
      return wp
    end
  end
end

function minion()
  return string.find(Me.Name, " for ") ~= nil
end

-- Only the Golem counts here.  An enemy minion close to the middle is the one
-- to stop, and weakening a unit for later is worth little when it comes back
-- after it dies anyway.
local baseHurt = hurtValue
function hurtValue(act, target)
  local v = baseHurt(act, target)
  if act.Damage == 0 then
    v = v / 3
  end
  local wp = middle()
  if wp and string.find(target.Name, " for ") and dist(target.Pos, wp.Pos) <= 10 then
    v = v * 2
  end
  return v
end

-- More ap gets a minion to the middle sooner, in a fight or not.
local baseHelp = helpValue
function helpValue(act, why, target)
  local v = baseHelp(act, why, target)
  local wp = middle()
  if why == "buff" and wp and string.find(target.Name, " for ") and dist(target.Pos, wp.Pos) > 2 then
    for _, c in pairs(act.Conditions) do
      if string.find(c, "^AP %+") and not target.Conditions[c] then
        v = math.max(v, 3 * chance(act, target))
      end
    end
  end
  return v
end

-- Summons once a turn, on the side nearest the middle.
function summonToward(pos)
  if summoned then
    return false
  end
  for name, act in pairs(Me.Actions) do
    if act.Type == "Summon" and act.Ap <= Me.ApCur and act.Ammo > 0 then
      local points = {}
      for r = 1, act.Range do
        for _, p in pairs(around(Me.Pos, r)) do
          table.insert(points, p)
        end
      end
      table.sort(points, function(a, b) return dist(a, pos) < dist(b, pos) end)
      for _, p in pairs(points) do
        if Do.Summon(name, p) then
          summoned = true
          return true
        end
      end
    end
  end
  return false
end

-- Makes for one of the subjects still to be chosen, picked at random so the
-- sides don't end up the same every game.
function choose()
  local wps = Utils.Waypoints()
  if table.getn(wps) == 0 then
    return false
  end
  local target
  for _, wp in pairs(wps) do
    if wp.Name == Pick then
      target = wp
    end
  end
  if not target then
    target = wps[Utils.Rand(table.getn(wps))]
    Pick = target.Name
  end
  return run(target, 1)
end

-- Walks to within radius of a waypoint.  In the middle the level script
-- takes it from there.
function run(wp, radius)
  local points = {}
  for _, p in pairs(around(wp.Pos, radius)) do
    if inside(p, {Pos = wp.Pos, Radius = radius}) then
      table.insert(points, p)
    end
  end
  return moveTo(points)
end

-- Every door in the house starts shut and no path goes through a shut door,
-- so a unit that can't get to the middle makes for the door of its room
-- nearest the middle, opens it if it's shut, and steps through.
function throughDoor(pos)
  local room = Utils.RoomContaining(Me)
  if not room then
    return false
  end
  local door, near
  for _, d in pairs(Utils.AllDoorsOn(room)) do
    for _, p in pairs(Utils.DoorPositions(d)) do
      if not near or dist(p, pos) < dist(near, pos) then
        door, near = d, p
      end
    end
  end
  if not door then
    return false
  end
  if Utils.DoorIsOpen(door) then
    return moveTo({near})
  end
  local cells = Utils.DoorPositions(door)
  for _, p in pairs(cells) do
    if p.X == Me.Pos.X and p.Y == Me.Pos.Y then
      local ap = Me.ApCur
      Do.DoorToggle(door)
      return not Utils.Exists(Me) or Me.ApCur < ap
    end
  end
  return moveTo(cells)
end

function Think()
  prepare()
  -- Bohn is a master and Evans isn't, but here neither is worth more than
  -- the other.
  Masters = {}
  for i = 1, 20 do
    if not Utils.Exists(Me) or Me.ApCur <= 0 then
      return
    end
    local wp = middle()
    local acted
    if not wp then
      acted = choose() or best(1000)
    elseif minion() then
      acted = run(wp, 2) or throughDoor(wp.Pos) or best(1000)
    else
      acted = summonToward(wp.Pos) or best(2) or objective() or throughDoor(wp.Pos) or best(1000)
    end
    if not acted then
      return
    end
  end
end
