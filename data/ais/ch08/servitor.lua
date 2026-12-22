include("ais/default.lua")

-- The Chaos Child's servitors keep close to him, since the Intruders win if
-- they reach him with no one nearby (see Lvl08.lua).  They only fight what
-- they can reach without leaving him, and otherwise follow him about.
Leash = 4

function steps(a, b)
  return math.abs(a.X - b.X) + math.abs(a.Y - b.Y)
end

function Think()
  prepare()
  for i = 1, 20 do
    if not Utils.Exists(Me) or Me.ApCur <= 0 then
      return
    end
    local kid = Cheat.GetEntsByName("Chaos Child")[1]
    if not kid then
      return
    end
    local d = steps(Me.Pos, kid.Pos)
    local acted
    if d > Leash then
      local points = {}
      for _, p in pairs(around(kid.Pos, Leash - 1)) do
        if steps(p, kid.Pos) < Leash then
          table.insert(points, p)
        end
      end
      acted = moveTo(points) or best(0)
    else
      acted = best(Leash - d)
    end
    if not acted then
      return
    end
  end
end
