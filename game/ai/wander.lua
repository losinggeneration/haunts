-- Wander walks through a door of the room this unit is in, preferring the
-- doors it has been through the least so it explores rather than pacing back
-- and forth. The engine calls it when a computer unit's Think spent no ap,
-- since most unit ais only act on enemies their side can already see.
Trail = {}

function Wander()
  local room = Utils.RoomContaining(Me)
  if not room then
    return false
  end
  local doors = {}
  for _, door in pairs(Utils.AllDoorsOn(room)) do
    local cells = Utils.DoorPositions(door)
    if table.getn(cells) > 0 then
      -- A door's cells are the same from either side, so the first one names it.
      local key = cells[1].X .. "," .. cells[1].Y
      table.insert(doors, Utils.Rand(table.getn(doors) + 1), {key = key, cells = cells})
    end
  end
  table.sort(doors, function(a, b) return (Trail[a.key] or 0) < (Trail[b.key] or 0) end)
  for _, door in pairs(doors) do
    -- A door's cells are on both sides of it, leaving out the one this unit
    -- stands on takes it through.
    local cells = {}
    for _, p in pairs(door.cells) do
      if p.X ~= Me.Pos.X or p.Y ~= Me.Pos.Y then
        table.insert(cells, p)
      end
    end
    local ap = Me.ApCur
    if table.getn(cells) > 0 then
      Do.Move(cells, 1000)
      if not Utils.Exists(Me) or Me.ApCur < ap then
        Trail[door.key] = (Trail[door.key] or 0) + 1
        return true
      end
    end
  end
  return false
end
