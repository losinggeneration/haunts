-- The Klorthos stay back and let what they summon do the work.  Once a turn
-- they summon the strongest thing they can afford: golems as close to the
-- Engine as they can, everything else as close to the nearest intruder.
function Think()
  summonBest()
  return false
end

function summonBest()
  local best
  for name, act in pairs(Me.Actions) do
    if act.Type == "Summon" and act.Ap <= Me.ApCur and act.Ammo > 0 then
      if not best or act.Ap > Me.Actions[best].Ap then
        best = name
      end
    end
  end
  if not best then
    return false
  end
  local goal = GetTarget()
  if best == "Summon Golem Prototype" then
    goal = GetDevice()
  end
  local r = Me.Actions[best].Range
  local points = {}
  for dx = -r, r do
    for dy = -r, r do
      if dx ~= 0 or dy ~= 0 then
        table.insert(points, {X = Me.Pos.X + dx, Y = Me.Pos.Y + dy})
      end
    end
  end
  if goal then
    table.sort(points, function(a, b) return distance(a, goal.Pos) < distance(b, goal.Pos) end)
  end
  for _, pos in pairs(points) do
    if Do.Summon(best, pos) then
      return true
    end
  end
  return false
end
