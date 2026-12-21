function Think()
  for _, ent in pairs(AllDenizens()) do
    while IsActive(ent) do
      ExecDenizen(ent)
    end
  end
end
