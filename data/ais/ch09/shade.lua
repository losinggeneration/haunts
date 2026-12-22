-- Shades attack any intruder they can reach, and otherwise head for the
-- Engine, which is where the intruders will be.
function Think()
  while CrushIntruder(nil, nil, "Chill Touch", nil, nil) do
  end
  local engine = GetDevice()
  if engine and Utils.Exists(Me) then
    WalkTo(engine, 1)
  end
  return false
end
