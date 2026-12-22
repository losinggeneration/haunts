-- The Chaos Child goes from toy to toy, and leaves the fighting to the
-- grown-ups.
function Think()
  local toy = Cheat.GetEntsByName("Toy")[1]
  if toy then
    WalkTo(toy, 2)
  end
end
