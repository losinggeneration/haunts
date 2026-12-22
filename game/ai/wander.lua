-- Wander walks through a random door of the room this unit is in. The engine
-- calls it when a computer unit's Think spent no ap, since most unit ais only
-- act on enemies their side can already see.
function Wander()
  local room = Utils.RoomContaining(Me)
  if not room then
    return false
  end
  local doors = {}
  for _, door in pairs(Utils.AllDoorsOn(room)) do
    table.insert(doors, Utils.Rand(table.getn(doors) + 1), door)
  end
  for _, door in pairs(doors) do
    -- A door's cells are on both sides of it, leaving out the one this unit
    -- stands on takes it through.
    local cells = {}
    for _, p in pairs(Utils.DoorPositions(door)) do
      if p.X ~= Me.Pos.X or p.Y ~= Me.Pos.Y then
        table.insert(cells, p)
      end
    end
    local ap = Me.ApCur
    if table.getn(cells) > 0 then
      Do.Move(cells, 1000)
      if not Utils.Exists(Me) or Me.ApCur < ap then
        return true
      end
    end
  end
  return false
end
