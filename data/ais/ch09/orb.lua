function Think()
  target = GetTarget()
  if target then
  	print("doingstuff")
    HeadTowards(target.Pos)
    print("Didstuff")
  end
  return false
end
