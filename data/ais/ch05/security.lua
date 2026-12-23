include("ais/default.lua")

-- Level 5's security team.  Until the ritual starts every Denizen is a
-- patron, and laying a hand on the wrong one gets the guard arrested, so it
-- only accuses, and only the Prime Suspect.  The rest of the time it keeps
-- close to whoever is most suspect.  Once the ritual starts it's the
-- default ai, which makes for the Ancient One.

local monsters = {["Ancient One"] = true, Corpse = true}

local baseHurt = hurtValue
function hurtValue(act, target)
  if not monsters[target.Name] then
    return 0
  end
  return baseHurt(act, target)
end

-- The patrons it can see, the suspects among them, and the Prime Suspect.
function patrons()
  local all, suspects, prime = {}, {}, nil
  for _, e in pairs(Utils.NearestNEntities(8, "denizen")) do
    if not monsters[e.Name] then
      table.insert(all, e)
      if e.Conditions["Prime Suspect"] then
        prime = e
      end
      if e.Conditions["Suspicious"] then
        table.insert(suspects, e)
      end
    end
  end
  return all, suspects, prime
end

function accuse()
  local _, _, prime = patrons()
  if not prime or not Me.Actions["Accuse"] then
    return false
  end
  return use("Accuse", prime)
end

function shadow()
  local all, suspects, prime = patrons()
  local list = suspects
  if prime then
    list = {prime}
  elseif table.getn(list) == 0 then
    list = all
  end
  local target = list[1]
  if not target or dist(Me.Pos, target.Pos) <= 4 then
    return false
  end
  return moveTo(within(target.Pos, 3))
end

function Think()
  prepare()
  for i = 1, 20 do
    if not Utils.Exists(Me) or Me.ApCur <= 0 then
      return
    end
    local acted = accuse() or best(2) or useObject() or objective() or (not Hold and best(1000)) or shadow()
    if not acted then
      return
    end
  end
end
