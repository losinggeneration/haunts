include("ais/default.lua")

-- In level 4 the Intruders win by keeping beacons lit in the five chambers,
-- and biting one of the Intruders sends Orlac back to her lair (see
-- Lvl04.lua).  So she puts out the beacons first, most of all the ones in a
-- chamber that isn't cleansed yet, which the level marks with one of her
-- waypoints.  She only goes for the Intruders when there's no beacon to go
-- for.

local beaconsOnly = false

-- A beacon still cleansing a chamber has one of her waypoints on it.
function burning(target)
  for _, wp in pairs(Utils.Waypoints()) do
    if wp.Pos.X == target.Pos.X and wp.Pos.Y == target.Pos.Y then
      return true
    end
  end
  return false
end

local baseHurt = hurtValue
function hurtValue(act, target)
  local v = baseHurt(act, target)
  if target.Name ~= "Beacon" then
    if beaconsOnly then
      return 0
    end
    return v
  end
  if burning(target) then
    return v * 2
  end
  return v
end

function beacons()
  beaconsOnly = true
  local acted = best(1000)
  beaconsOnly = false
  return acted
end

function Think()
  prepare()
  for i = 1, 20 do
    if not Utils.Exists(Me) or Me.ApCur <= 0 then
      return
    end
    if not (beacons() or objective() or best(1000)) then
      return
    end
  end
end
