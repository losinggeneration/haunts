include("ais/default.lua")

-- Level 5's patrons.  One of them is Ses-kalla in disguise, and he knows it
-- because he starts his turn with more ap than a patron has.  He makes for
-- the nearest artifact no faster than a patron could walk, since moving
-- further than that gives him away, and starts the ritual once he has
-- enough of them or security is on to him.  The real patrons drift toward
-- the artifact nearest him, so they're standing close by when it goes
-- missing too.

RitualAt = 6 -- artifacts, counting the one he came with
Stray = 30 -- percent of the time a patron goes its own way

function disguised(e)
  return e.ApCur > e.ApMax
end

function artifacts()
  return 11 - table.getn(Utils.Waypoints())
end

function nearestWaypoint(pos)
  local pick, near
  for _, wp in pairs(Utils.Waypoints()) do
    local d = dist(pos, wp.Pos)
    if not near or d < near then
      pick, near = wp, d
    end
  end
  return pick
end

-- Where he can stand to steal the artifact at pos.
function reach(pos)
  local points = {}
  for _, p in pairs(around(pos, 2)) do
    if math.abs(p.X - pos.X) + math.abs(p.Y - pos.Y) <= 2 then
      table.insert(points, p)
    end
  end
  return points
end

function ritual()
  local found = artifacts()
  local cornered = Me.Conditions["Prime Suspect"]
  if found >= RitualAt or table.getn(Utils.Waypoints()) == 0 or (cornered and found >= 3) then
    return Do.BasicAttack("Start Summon", Me)
  end
  return false
end

function Think()
  if disguised(Me) then
    if ritual() then
      return
    end
    local wp = nearestWaypoint(Me.Pos)
    if wp then
      Do.Move(reach(wp.Pos), Me.ApMax)
    end
    if Utils.Exists(Me) then
      ritual()
    end
    return
  end

  local wp
  for _, a in pairs(Utils.NearestNEntities(8, friends())) do
    if disguised(a) then
      wp = nearestWaypoint(a.Pos)
    end
  end
  local wps = Utils.Waypoints()
  if not wp or Utils.Rand(100) <= Stray then
    wp = wps[Utils.Rand(table.getn(wps))]
  end
  if wp and dist(Me.Pos, wp.Pos) > 3 then
    Do.Move(within(wp.Pos, 3), Me.ApCur)
  end
end
