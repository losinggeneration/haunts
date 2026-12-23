include("ais/default.lua")

-- Everyone on level 2 makes for the open rift.  Units block the way, so one
-- standing in a doorway can cut it off.  Then this gets as close as it can.
-- If it can't get anywhere near, the Intruders explore, which may show them
-- what's in the way, and the Golem waits for its servitors to move.

HoldWhenBlocked = false

local reach = objective
function objective()
  if reach() then
    return true
  end
  local wp = waypoint()
  if Hold or not wp then
    return false
  end
  if moveTo(within(wp.Pos, 8)) then
    return true
  end
  Hold = HoldWhenBlocked
  return false
end

-- When the Golem is waiting at the rift, getting there beats fighting.
function waiting()
  local wp = waypoint()
  for _, m in pairs(Utils.NearestNEntities(1, "master")) do
    if wp and inside(m.Pos, wp) then
      return true
    end
  end
  return false
end

local think = Think
function Think()
  if not Me.Side.Intruder then
    return think()
  end
  prepare()
  for i = 1, 20 do
    if not Utils.Exists(Me) or Me.ApCur <= 0 then
      return
    end
    if not waiting() then
      return think()
    end
    if not (objective() or best(1000)) then
      return
    end
  end
end
