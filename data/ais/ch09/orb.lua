-- Orbs float up to the nearest intruder, where the level blows them up.
function Think()
  local target = GetTarget()
  if target then
    WalkTo(target, 1)
  end
  return false
end
