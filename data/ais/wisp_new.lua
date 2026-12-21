-- wisp new
-- look at moving away from everyone


function Think()
	intruder = Utils.NearestNEntities (1, "intruder")[1]
	if intruder == nil then
		return
	end
	moveWithinRangeAndAttack (4, "Ectoplasmic Discharge", intruder)
end
