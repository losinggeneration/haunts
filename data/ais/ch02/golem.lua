include("ais/ch02/rift.lua")

HoldWhenBlocked = true

-- The Golem makes for the open rift, and only fights what's in its way.  Once
-- the rifts are all closed it hunts.

function Think()
  prepare()
  for i = 1, 20 do
    if not Utils.Exists(Me) or Me.ApCur <= 0 then
      return
    end
    local acted
    if waypoint() then
      acted = objective() or best(0)
    else
      acted = best(1000)
    end
    if not acted then
      return
    end
  end
end
