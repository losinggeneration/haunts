include("ais/default.lua")

-- Tyree's staff go for whoever carries the formula first.
local value = hurtValue
function hurtValue(act, target)
  local v = value(act, target)
  if target.Conditions["Carrying Antidote"] then
    v = v * 2
  end
  return v
end
