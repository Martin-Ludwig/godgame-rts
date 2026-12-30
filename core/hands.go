package core

// The god has two hands and creates only beginnings: a force in the left one, matter in
// the right one. What becomes of it is up to the world.

// Cast uses a force at p and says what happened.
func (w *World) Cast(f Force, p Place) string {
	if w.At(p).Thing == LairThing && f != Air {
		w.shake(p, [...]int{Water: 0, Earth: shakeEarth, Fire: shakeFire}[f])
		return sayLair
	}
	say := w.cast(f, p)
	if w.grant() {
		return sayThanks
	}
	return say
}

func (w *World) cast(f Force, p Place) string {
	t := w.At(p)
	switch f {
	case Water:
		for y := p.Y - 1; y <= p.Y+1; y++ {
			for x := p.X - 1; x <= p.X+1; x++ {
				if n := (Place{x, y}); n.inside() && w.At(n).Ground != Sea {
					w.At(n).rain()
				}
			}
		}
		return sayRain
	case Earth: // presses the ground up from below
		w.quake(p)
		if t.Ground == Rock {
			return sayTop
		}
		t.Ground++
		if t.Ground == Rock {
			t.Plant, t.Age, t.Fire, t.Fruit = NoPlant, 0, 0, 0
		}
		return sayLift
	case Fire:
		if t.Fire > 0 {
			return sayBurning
		}
		t.Wet = max(t.Wet-rainWet, 0) // the heat dries first
		switch {
		case t.Plant < Sprout:
			t.Plant, t.Age = NoPlant, 0
			return sayNoFuel
		case !t.ignite():
			return sayTooWet
		}
		return sayFire
	case Air: // every gust turns the wind by a quarter
		w.Wind = w.Wind%North + 1
		w.WindLeft = windTime
		return w.Wind.String()
	}
	return ""
}

func (t *Tile) rain() {
	t.Wet = min(t.Wet+rainWet, fullWet)
	t.Fire = 0
}

// Put lays down matter at p and says what happened.
func (w *World) Put(m Matter, p Place) string {
	say := w.put(m, p)
	if w.grant() {
		return sayThanks
	}
	return say
}

func (w *World) put(m Matter, p Place) string {
	t := w.At(p)
	if t.Fire > 0 {
		return sayBurning
	}
	switch m {
	case Seed:
		switch {
		case t.Ground == Sea:
			return saySeaSeed
		case t.Ground != Meadow:
			return sayNoSeed
		case !t.sow():
			return sayTaken
		}
		return saySeed
	case Soil:
		switch {
		case t.Ground == Sea:
			t.Ground = Sand
			return saySand
		case t.Ground == Meadow:
			return sayIsSoil
		case t.Thing != NoThing:
			return sayTaken
		}
		t.Ground = Meadow
		return saySoil
	case Stone, Ore:
		if w.mend(m, p) {
			return sayMend
		}
		thing, say := StoneThing, sayStone
		if m == Ore {
			thing, say = OreThing, sayOre
		}
		if p.far(w.Village.Home) <= shapeNear && len(w.Village.People) > 0 {
			say = sayShape
			if !w.Village.room() {
				say = sayNoRoom
			}
		}
		return w.lay(t, thing, say)
	}
	return ""
}

func (w *World) lay(t *Tile, thing Thing, say string) string {
	switch {
	case t.Ground == Sea && thing == StoneThing:
		t.Ground = Sand
		return saySand
	case t.Ground == Sea:
		return saySunk
	case t.Plant != NoPlant || t.Thing != NoThing:
		return sayTaken
	}
	t.Thing = thing
	return say
}
