function Think()
  while CrushIntruder(nil, nil, "Feast", nil, nil) do
  end
  target = Utils.NearestNEntities(1, "intruder")[1]
  if target then
  	print("doingstuff")
    HeadTowards(target.Pos)
    print("Didstuff")
  end
  return false
end
