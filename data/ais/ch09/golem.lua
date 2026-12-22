function Think()
  target = GetDevice()
  if target then
  	print("doingstuff")
    HeadTowards(target.Pos)
    print("Didstuff")
  end
  return false
end
