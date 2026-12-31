package core

import "slices"

// The people shape golems out of matter that lies near the camp and wake them with
// magic. Which matter lies there is up to the god: stone becomes a guard, ore a warrior.

// Clay is what a golem is made of.
type Clay uint8

const (
	OfStone Clay = iota
	OfOre
)

// Golem is a helper that needs neither food nor water.
type Golem struct {
	ID     int   `json:"id"`
	Clay   Clay  `json:"clay"`
	At     Place `json:"at"`
	From   Place `json:"from"`
	Step   int   `json:"step"`
	Long   int   `json:"long"`
	Wait   int   `json:"wait"`
	Health int   `json:"health"`
	Age    int   `json:"age"`
	Fights bool  `json:"fights,omitempty"`
}

func (g Golem) describe() string {
	s := g.Clay.String()
	if g.Fights {
		return s + " zieht in den Kampf"
	}
	return s + " bewacht das Lager"
}

// Shaped is how much of the golem is done that somebody works on, from 0 to 1.
func (p Person) Shaped() float32 { return float32(p.Work) / shapeTime }

func (v *Village) adults() int {
	n := 0
	for _, p := range v.People {
		if !p.Child() {
			n++
		}
	}
	return n
}

// room reports whether the village is large enough for one more golem.
func (v *Village) room() bool { return len(v.Golems) < v.adults()/peoplePerGolem }

func (w *World) material(p Place) bool {
	thing := w.At(p).Thing
	return (thing == StoneThing || thing == OreThing) && p.far(w.Village.Home) <= shapeNear && w.Village.Knows(p)
}

// shape lets somebody make a golem, if there is matter, food and room for one. One golem
// is made at a time.
func (w *World) shape(p *Person) (next Place, busy bool) {
	v := &w.Village
	if !v.room() || v.Store < shapeCost {
		p.Work = 0
		return p.At, false
	}
	for i := range v.People {
		if q := &v.People[i]; q.ID != p.ID && q.Goal == Shape {
			return p.At, false
		}
	}
	step, steps, found := w.route(p.At, p.ID, func(q Place) bool {
		_, near := w.beside(q)
		return near
	})
	if !found {
		p.Work = 0
		return p.At, false
	}
	p.Goal = Shape
	if steps > 0 {
		p.Work = 0
		return step, true
	}
	at, _ := w.beside(p.At)
	p.Mark = at
	if p.Work++; p.Work < shapeTime {
		return p.At, true
	}
	p.Work, p.Goal = 0, Rest
	g := Golem{ID: v.Shaped, At: at, From: at, Health: full, Wait: TicksPerSecond}
	if w.At(at).Thing == OreThing {
		g.Clay = OfOre
	}
	w.At(at).Thing = NoThing
	v.Shaped++
	v.Store -= shapeCost
	v.Golems = append(v.Golems, g)
	w.news = append(w.news, p.name()+newsAwake+g.Clay.String())
	return p.At, true
}

// beside returns matter for a golem at a place or next to it.
func (w *World) beside(p Place) (Place, bool) {
	if w.material(p) {
		return p, true
	}
	for _, d := range around {
		if n := p.plus(d); n.inside() && w.material(n) {
			return n, true
		}
	}
	return p, false
}

// mend makes a hurt golem whole again when the god gives it the matter it is made of.
func (w *World) mend(m Matter, at Place) bool {
	for i := range w.Village.Golems {
		g := &w.Village.Golems[i]
		if g.At == at && g.Health < full && (m == Stone && g.Clay == OfStone || m == Ore && g.Clay == OfOre) {
			g.Health = full
			w.mark(at, GoodMark, markWhole)
			return true
		}
	}
	return false
}

// stand lets a tick pass for the golems.
func (w *World) stand() {
	v := &w.Village
	for i := range v.Golems {
		w.guard(&v.Golems[i])
	}
	v.Golems = slices.DeleteFunc(v.Golems, func(g Golem) bool {
		if g.Health > 0 {
			return false
		}
		w.news = append(w.news, g.Clay.String()+newsCrumbled)
		return true
	})
}

func (w *World) guard(g *Golem) {
	g.Age++
	t := w.At(g.At)
	if t.Fire > 0 && g.Age%2 == 0 || g.Clay == OfOre && t.Wet > burnWet && g.Age%6 == 0 {
		g.Health--
	}
	if g.At.far(w.Village.Home) <= 3 && g.Age%golemHeals == 0 && len(w.Raid.Robots) == 0 {
		g.Health = min(g.Health+1, full)
	}
	if g.Step > 0 {
		g.Step--
		return
	}
	g.From = g.At
	if g.Wait > 0 {
		g.Wait--
		return
	}
	if next := w.post(g); next != g.At {
		g.At, g.Long = next, golemTime[g.Clay]
		if w.At(next).Ground == Rock {
			g.Long *= 2
		}
		g.Step = g.Long - 1
	}
}

// post decides the next step of a golem.
func (w *World) post(g *Golem) Place {
	home := w.Village.Home
	var foe *Robot
	w.foes(func(m *Robot) {
		if (m.At.far(home) <= golemReach[g.Clay] || m.At.far(g.At) <= golemSight) && (foe == nil || m.At.far(g.At) < foe.At.far(g.At)) {
			foe = m
		}
	})
	if g.Fights = foe != nil; g.Fights {
		if foe.At.far(g.At) <= 1 {
			foe.Health, g.Wait = foe.Health-golemHit[g.Clay], golemBeat
			return g.At
		}
		if step, _, found := w.route(g.At, g.ID, func(q Place) bool { return q.far(foe.At) <= 1 }); found {
			return step
		}
	}
	if l := w.campaign(); l != nil && g.Clay == OfOre && g.Health > golemTired {
		g.Fights = true
		if g.At.far(l.At) <= 1 {
			l.Health, g.Wait = l.Health-golemHit[g.Clay]/4, golemBeat
			return g.At
		}
		if step, _, found := w.route(g.At, g.ID, func(q Place) bool { return q.far(l.At) <= 1 }); found {
			return step
		}
	}
	if g.At.far(home) > 3 {
		step, _, _ := w.route(g.At, g.ID, func(q Place) bool { return q.far(home) <= 1 })
		return step
	}
	g.Wait = 20 + int(w.chance(g.At, 300+g.ID)*50)
	if n := g.At.plus(around[int(w.chance(g.At, 340+g.ID)*4)]); n.inside() && w.open(n) {
		return n
	}
	return g.At
}
