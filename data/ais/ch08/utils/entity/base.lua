-- Walks Me as far as it can this turn toward a spot within r steps of
-- target.  If there's no way through, it opens the next door on the way.
function WalkTo(target, r)
  local points = {}
  for dx = -r, r do
    for dy = -r, r do
      local d = math.abs(dx) + math.abs(dy)
      if d > 0 and d <= r then
        table.insert(points, {X = target.Pos.X + dx, Y = target.Pos.Y + dy})
      end
    end
  end
  local ap = Me.ApCur
  Do.Move(points, 1000)
  if not Utils.Exists(Me) or Me.ApCur < ap then
    return true
  end

  local here = Utils.RoomContaining(Me)
  local there = Utils.RoomContaining(target)
  if not here or not there then
    return false
  end
  local path = Utils.RoomPath(here, there)
  if not path or table.getn(path) == 0 then
    return false
  end
  local doors = Utils.AllDoorsBetween(here, path[1])
  if table.getn(doors) == 0 then
    return false
  end
  if not Utils.DoorIsOpen(doors[1]) then
    Do.Move(Utils.DoorPositions(doors[1]), 1000)
    if not Me.Actions["Interact"] or not Do.DoorToggle(doors[1]) then
      return false
    end
  end
  Do.Move(Utils.RoomPositions(path[1]), 1000)
  return true
end
