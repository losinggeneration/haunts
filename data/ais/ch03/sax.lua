include("ais/default.lua")

-- Lt. Sax and the patients he frees.  Until the formula is taken they make
-- for whichever is nearest of it and the patients still to free.  Then
-- whoever carries it runs for the way out, handing it to a healthier ally
-- when hurt, and the rest go with them.

function carrier()
  for _, a in pairs(Utils.NearestNEntities(4, "intruder")) do
    if a.Conditions["Carrying Antidote"] then
      return a
    end
  end
end

-- The waypoint to make for: the level names them Waypoint1 for the formula,
-- Waypoint2 for the way out and Patient<id> for each patient.  Once the
-- formula is taken the others keep close to whoever carries it.
function waypoint()
  local escape, nearest, best
  for _, wp in ipairs(Utils.Waypoints()) do
    if wp.Name == "Waypoint2" then
      escape = wp
    else
      local d = dist(Me.Pos, wp.Pos)
      if not best or d < best then
        nearest, best = wp, d
      end
    end
  end
  local c = carrier()
  if escape and c and c.id ~= Me.id then
    return {Name = "Carrier", Pos = c.Pos, Radius = 2}
  end
  return escape or nearest
end

-- Heads for the way out, or as close to it as it can get when it's blocked.
function escape()
  if objective() then
    return true
  end
  local wp = waypoint()
  return wp and moveTo(within(wp.Pos, 6))
end

-- Hands the formula to the healthiest ally next to it, if that's a lot
-- healthier.
function handOver()
  if Me.HpCur > 6 or not Me.Actions["Hand Antidote"] then
    return false
  end
  for _, a in pairs(Utils.NearestNEntities(4, "intruder")) do
    if a.id ~= Me.id and a.HpCur > Me.HpCur + 4 and dist(Me.Pos, a.Pos) <= 1 then
      return Do.BasicAttack("Hand Antidote", a)
    end
  end
  return false
end

local think = Think
function Think()
  if not Me.Conditions["Carrying Antidote"] then
    return think()
  end
  prepare()
  for i = 1, 20 do
    if not Utils.Exists(Me) or Me.ApCur <= 0 then
      return
    end
    -- Running beats fighting.
    if not (handOver() or escape() or best(0)) then
      return
    end
  end
end
