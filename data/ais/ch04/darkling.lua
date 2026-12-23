include("ais/default.lua")

-- Level 4's Darklings are made of darkness and go for the beacons first.
-- One that steps into a beacon's light loses the rest of its turn, but it
-- starts the next one next to the beacon with all its ap.

local baseHurt = hurtValue
function hurtValue(act, target)
  local v = baseHurt(act, target)
  if target.Name == "Beacon" then
    return v * 4
  end
  return v
end
