include("ais/default.lua")

-- Level 4's bogeymen, Tyree's escaped experiments, would rather feast on the
-- Intruders than smash their beacons.

local baseHurt = hurtValue
function hurtValue(act, target)
  if target.Name == "Beacon" then
    return 0
  end
  return baseHurt(act, target)
end
