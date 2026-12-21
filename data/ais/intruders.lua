function Think()
  for _, ent in pairs(AllIntruders()) do
    while IsActive(ent) do
      ExecIntruder(ent)
    end
  end
end
