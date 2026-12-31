package core

import "strconv"

// The god has two hands and creates only beginnings: a force in the left one, matter in
// the right one. What becomes of it is up to the world.

// Cast uses a force at p and says what happened.
func (w *World) Cast(f Force, p Place) string {
	say := ""
	if f != Air && w.At(p).Thing == LairThing {
		w.shake(p, [...]int{Water: 0, Earth: shakeEarth, Fire: shakeFire}[f])
		say = sayLair
	} else {
		say = w.cast(f, p)
	}
	if n := w.smite(f, p); n == 1 {
		say += sayOneFoe
	} else if n > 1 {
		say += ", " + strconv.Itoa(n) + sayFoes
	}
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
				n := Place{x, y}
				if !n.inside() || w.At(n).Ground == Sea {
					continue
				}
				switch t := w.At(n); {
				case t.Fire > 0:
					w.mark(n, GoodMark, markOut)
				case t.Plant != NoPlant && !t.Damp():
					w.mark(n, GoodMark, markGrows)
				}
				w.At(n).rain()
			}
		}
		return sayRain
	case Earth: // presses the ground up from below
		if t.Ground == Rock {
			return sayTop
		}
		t.Ground++
		if t.Ground == Rock {
			t.Plant, t.Age, t.Fire, t.Fruit = NoPlant, 0, 0, 0
		}
		return sayLift
	case Fire:
		switch {
		case t.Fire > 0:
			return sayBurning
		case t.Ground == Sea:
			return saySteam
		}
		t.Wet = max(t.Wet-rainWet, 0) // the heat dries first
		switch {
		case t.ignite():
			return sayFire
		case t.Wet > burnWet:
			return sayTooWet
		}
		if t.Plant < Sprout {
			t.Plant, t.Age = NoPlant, 0
		}
		t.Fire = grassTime // bare ground does not burn for long
		return sayFlames
	case Air:
		w.Wind = w.Gust(p)
		w.WindLeft = windTime
		w.fan(p)
		return sayGust + w.Wind.toward()
	}
	return ""
}

// Gust is where the wind would blow: from the camp through p. At the camp itself it turns.
func (w *World) Gust(p Place) Wind {
	dx, dy := p.X-w.Village.Home.X, p.Y-w.Village.Home.Y
	switch {
	case dx == 0 && dy == 0:
		return w.Wind%North + 1
	case abs(dx) >= abs(dy) && dx > 0:
		return East
	case abs(dx) >= abs(dy):
		return West
	case dy > 0:
		return South
	}
	return North
}

// fan drives fire on at once and blows the mist away from land that borders on it.
func (w *World) fan(p Place) {
	d := around[w.Wind-1]
	var burning []Place
	for y := p.Y - gustReach; y <= p.Y+gustReach; y++ {
		for x := p.X - gustReach; x <= p.X+gustReach; x++ {
			if n := (Place{x, y}); n.inside() && n.far(p) <= gustReach && w.At(n).Fire > 0 {
				burning = append(burning, n)
			}
		}
	}
	for _, n := range burning {
		for range 2 {
			if n = n.plus(d); n.inside() {
				w.At(n).ignite()
			}
		}
	}
	if !w.Village.Knows(p) { // only where the people know the way
		return
	}
	cleared := false
	for i := range mistReach + 1 {
		for side := -1 - i/3; side <= 1+i/3; side++ {
			n := Place{p.X + d.X*i + d.Y*side, p.Y + d.Y*i + d.X*side}
			if n.inside() && !w.Village.Sees(n) {
				w.Village.Mind[n.Y*Width+n.X] |= glimpsed
				cleared = true
			}
		}
	}
	if cleared {
		w.mark(p.plus(d), GoodMark, markMist)
	}
}

// smite does to the enemies around p what the force does, and returns how many were hit.
func (w *World) smite(f Force, p Place) int {
	hit := 0
	w.foes(func(m *Robot) {
		reach, harm := 1, [...]int{Water: waterHarm, Earth: quakeHarm, Fire: fireHarm, Air: gustHarm}[f]
		if f == Air {
			reach = gustReach
		}
		if m.At.far(p) > reach || m.Health <= 0 {
			return
		}
		hit++
		m.Health -= harm
		w.mark(m.At, HarmMark, "-"+strconv.Itoa(harm))
		switch f {
		case Earth:
			m.Wait = quakeTime
		case Air:
			w.push(m)
		}
	})
	return hit
}

// push blows somebody away.
func (w *World) push(m *Robot) {
	m.From = m.At
	for range gustPush {
		n := m.At.plus(around[w.Wind-1])
		if !n.inside() || !w.crushable(n) || w.At(n).Thing == StoneThing {
			break
		}
		m.At = n
	}
	m.Wait, m.Step, m.Long = gustStun, 0, 0
	if m.At != m.From {
		m.Long, m.Step = 4, 3
	}
}

// MarkKind says how a mark looks.
type MarkKind uint8

const (
	HarmMark MarkKind = iota
	GoodMark
)

// Mark is something that the picture shows for a moment above a place.
type Mark struct {
	Kind MarkKind
	At   Place
	Text string
}

func (w *World) mark(at Place, kind MarkKind, text string) {
	if len(w.marks) < 40 {
		w.marks = append(w.marks, Mark{kind, at, text})
	}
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
