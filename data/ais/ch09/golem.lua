-- Golems walk to the Engine, where the level blows them up.
function Think()
  local engine = GetDevice()
  if engine then
    WalkTo(engine, 2)
  end
  return false
end
