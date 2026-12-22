Action Objects
--------------

Action objects contain useful stats about an action.  Each type of action exports a different set of stats.

Movement

    act.Type
    -- "Move"


Interact

    act.Type
    -- "Interact"

    act.Ap
    act.Range
    -- Typical stats


Basic Attacks

    act.Type
    -- "Basic Attack"

    act.Name
    -- The name of this specific action.

    act.Ap
    act.Damage
    act.Strength
    act.Range
    -- Typical stats

    act.Ammo
    -- For actions with unlimited ammo this will be a large number (1000)

    act.Kind
    -- What the target resists it with, e.g. "Brutal" or "Terror".  Panic, Terror,
    -- AP, Attack, Corpus, Ego and Sight are resisted with Ego, everything else
    -- with Corpus.

    act.Conditions
    -- Array of the names of the conditions it gives a target it hits.

    act.Allies
    act.Enemies
    -- Whether it can target units on its user's side, and on the other side.


Aoe Attacks

    act.Type
    -- "Aoe Attack"

    act.Name
    -- The name of this specific action.

    act.Ap
    act.Damage
    act.Strength
    act.Range
    -- Typical stats

    act.Ammo
    -- For actions with unlimited ammo this will be a large number (1000)

    act.Diameter
    -- Diameter of the area affected by the aoe

    act.Kind
    act.Conditions
    -- Same as for basic attacks.


Summons

    act.Type
    -- "Summon"

    act.Name
    -- The name of this specific action.

    act.Ap
    act.Range
    -- Typical stats

    act.Ammo
    -- For actions with unlimited ammo this will be a large number (1000)

    act.Entity
    -- Name of the entity that this ability summons

    act.Los
    -- Whether or not this ability requires that its user has LoS to the its target, or if it is
    -- sufficient for a teammate to have LoS.
