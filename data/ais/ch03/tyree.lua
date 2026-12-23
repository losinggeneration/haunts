include("ais/default.lua")

-- Dr. Tyree sounds the alarm as soon as he sees an escapee, calls the next
-- shift once his staff are thinned out, and otherwise keeps them on their
-- feet.  The level ignores his sounding an alarm that's already sounding.

-- Orderlies only come once the alarm is sounding.
function alarmed()
  for _, e in pairs(Utils.NearestNEntities(30, "denizen")) do
    if e.Name == "Orderly" then
      return true
    end
  end
  return false
end

-- What his attendants and technicians are worth, as the level counts it,
-- and the nearest of his staff to call the next shift through.
function staff()
  local worth, nearest = 0, nil
  for _, e in pairs(Utils.NearestNEntities(30, "denizen")) do
    if e.Name == "Attendant" or e.Name == "Technician" then
      worth = worth + (e.Name == "Attendant" and 2 or 3)
    end
    if e.id ~= Me.id and not nearest then
      nearest = e
    end
  end
  return worth, nearest
end

-- Uses act on target, walking there first.  The second result is whether it
-- actually used it rather than only getting closer.
function reach(name, target)
  local act = Me.Actions[name]
  if not act or not target then
    return false, false
  end
  local ready = walk(act, target) == 0 and act.Ap <= Me.ApCur
  local acted = use(name, target)
  return acted, acted and ready
end

function Think()
  prepare()
  local identified, called = alarmed(), false
  for i = 1, 20 do
    if not Utils.Exists(Me) or Me.ApCur <= 0 then
      return
    end
    local acted = false
    if not identified then
      acted, identified = reach("Identify Escapee", Utils.NearestNEntities(1, "intruder")[1])
    end
    if not acted and not called then
      local worth, ally = staff()
      if worth <= 5 then
        acted, called = reach("Signal Shift Change", ally)
      end
    end
    acted = acted or best(1000) or objective()
    if not acted then
      return
    end
  end
end
