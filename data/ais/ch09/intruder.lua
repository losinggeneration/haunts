include("ais/default.lua")

-- In level 9 the Intruders win by keeping the Engine going until time runs
-- out (see Lvl09.lua).  Left to the default ai they went out hunting, spread
-- over the house, and the Serum Fiends picked them off one at a time.  So
-- they keep to a ring around the Engine, out of reach of the golems blowing
-- up next to it, put their wards and emitters down around it, and only fight
-- what comes close, the fiends first since they do the killing.

Near, Far = 4, 7 -- the ring, in cells from the Engine
MaxGuards = 2 -- wards and emitters kept up at once, 4 made it too easy

function engine()
  return Cheat.GetEntsByName("Belascic Purgation Engine")[1]
end

-- Cells from the Engine, counted the way the level counts them.
function fromEngine(pos)
  local e = engine()
  if not e then
    return 0
  end
  return math.abs(pos.X - e.Pos.X) + math.abs(pos.Y - e.Pos.Y)
end

local worth = {["Serum Fiend"] = 2, ["Golem Prototype"] = 1.5}

local baseHurt = hurtValue
function hurtValue(act, target)
  if fromEngine(target.Pos) > Far + 3 then
    return 0
  end
  return baseHurt(act, target) * (worth[target.Name] or 1)
end

-- The Eternal Eye can't do anything, so it isn't worth the ap.
local guards = {["Summon Caederal Ward"] = true, ["Summon Ectonic Emitter"] = true}
local guardNames = {["Caederal Ward"] = true, ["Ectonic Emitter"] = true}

-- Puts a ward or emitter down in the ring, toward the nearest enemy, once a
-- turn and while there are fewer than MaxGuards of them.
function guard()
  local e = engine()
  if summoned or not e then
    return false
  end
  local n = 0
  for _, a in pairs(Utils.NearestNEntities(20, "intruder")) do
    if guardNames[a.Name] then
      n = n + 1
    end
  end
  if n >= MaxGuards then
    return false
  end
  local foe = Utils.NearestNEntities(1, foes())[1]
  local mid = (Near + Far) / 2
  for name, act in pairs(Me.Actions) do
    if guards[name] and act.Ap <= Me.ApCur and act.Ammo > 0 then
      local points = {}
      for _, p in pairs(within(Me.Pos, act.Range)) do
        local d = fromEngine(p)
        if d >= Near and d <= Far then
          table.insert(points, p)
        end
      end
      table.sort(points, function(a, b)
        if foe then
          return dist(a, foe.Pos) < dist(b, foe.Pos)
        end
        return math.abs(fromEngine(a) - mid) < math.abs(fromEngine(b) - mid)
      end)
      for _, p in pairs(points) do
        if Do.Summon(name, p) then
          summoned = true
          return true
        end
      end
    end
  end
  return false
end

-- Walks back into the ring, or holds it.
function ring()
  local e = engine()
  if not e then
    return false
  end
  local d = fromEngine(Me.Pos)
  if d >= Near and d <= Far then
    Hold = true
    return false
  end
  local points = {}
  for _, p in pairs(around(e.Pos, Far)) do
    d = fromEngine(p)
    if d >= Near and d <= Far then
      table.insert(points, p)
    end
  end
  return moveTo(points)
end

function Think()
  prepare()
  for i = 1, 20 do
    if not Utils.Exists(Me) or Me.ApCur <= 0 then
      return
    end
    if not (best(2) or guard() or ring() or best(1000)) then
      return
    end
  end
end
