function Think()
  while CrushIntruder(nil, nil, "Chill Touch", nil, nil) do
  end
  target = Utils.NearestNEntities(1, "intruder")[1]
  if target then
  	print("doingstuff")
    HeadTowards(target)
    print("Didstuff")
  end
  return false
end
