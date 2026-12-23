include("ais/default.lua")

-- Level 7's Intruders search the wax figures for Bozeman.  Each figure still
-- to check is a waypoint, and they're spread all over the house in no
-- particular order, so each Intruder makes for the nearest one that none of
-- the others is nearer to.  Once he's found the only waypoint left is the
-- way out.
function waypoint()
  local allies = Utils.NearestNEntities(8, friends())
  local wps = Utils.Waypoints()
  local pick, near
  for _, wp in pairs(wps) do
    local d = dist(Me.Pos, wp.Pos)
    local mine = true
    for _, a in pairs(allies) do
      if a.id ~= Me.id and dist(a.Pos, wp.Pos) < d then
        mine = false
      end
    end
    if mine and (not near or d < near) then
      pick, near = wp, d
    end
  end
  return pick or wps[1]
end
