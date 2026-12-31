package core

import (
	"slices"
	"strconv"
)

// The people decide everything by themselves. The god only changes the world around
// them: they come to look at a deed they see, and they flee from fire.

// Goal is what somebody is after.
type Goal uint8

const (
	Rest Goal = iota
	Drink
	Eat
	Explore
	Gather
	Carry
	Look
	Flee
	Fight
	Shape
	Build
	Pray
)

// Person is one of the people.
type Person struct {
	ID     int   `json:"id"`
	At     Place `json:"at"`
	From   Place `json:"from"` // where the step began that is still going on
	Step   int   `json:"step"` // ticks until it ends
	Long   int   `json:"long"` // ticks it takes
	Wait   int   `json:"wait"` // ticks to stand still
	Goal   Goal  `json:"goal"`
	Mark   Place `json:"mark"` // the deed to look at or to flee from
	Thirst int   `json:"thirst"`
	Hunger int   `json:"hunger"`
	Health int   `json:"health"`
	Age    int   `json:"age"`             // in ticks
	Fruit  bool  `json:"fruit,omitempty"` // carried home
	Scared int   `json:"scared,omitempty"`
	Work   int   `json:"work,omitempty"` // on a golem
}

// Child reports whether the person is too young to work.
func (p Person) Child() bool { return p.Age < childTime }

func (p Person) name() string { return names[p.ID%len(names)] }

func (p Person) describe() string {
	switch {
	case p.Goal == Fight, p.Goal == Flee:
	case p.Thirst >= urgent:
		return p.name() + " hat großen Durst"
	case p.Hunger >= urgent:
		return p.name() + " hat großen Hunger"
	case p.Child() && p.Goal == Rest:
		return p.name() + " spielt"
	}
	return p.name() + " " + p.Goal.String()
}

// What the village remembers about a tile. It may be wrong until somebody looks again.
const (
	known = 1 << iota
	water
	food
	glimpsed // seen from afar, so the mist is gone
)

// Village is the people and all they share.
type Village struct {
	Home     Place               `json:"home"`
	People   []Person            `json:"people"`
	Store    int                 `json:"store"` // fruit
	Golems   []Golem             `json:"golems,omitempty"`
	Shaped   int                 `json:"shaped,omitempty"` // golems there have ever been
	Harm     int                 `json:"harm,omitempty"`   // of the camp, at full it is gone
	Born     int                 `json:"born"`             // how many there have ever been
	Wish     *Wish               `json:"wish,omitempty"`
	NextWish int                 `json:"nextWish,omitempty"`
	Faith    int                 `json:"faith,omitempty"` // wishes that were granted
	Joy      int                 `json:"joy,omitempty"`   // ticks that they still celebrate
	Site     *Site               `json:"site,omitempty"`
	Mind     [Height * Width]int `json:"mind"`
}

func (v *Village) valid() bool {
	for _, p := range v.People {
		if !p.At.inside() || !p.From.inside() || p.ID < 0 || p.Goal > Pray {
			return false
		}
	}
	for _, g := range v.Golems {
		if !g.At.inside() || !g.From.inside() || g.Clay > OfOre {
			return false
		}
	}
	if v.Wish != nil && (!v.Wish.At.inside() || v.Wish.Kind >= wishKinds) || v.Site != nil && (!v.Site.At.inside() || v.Site.Kind > StatueThing) {
		return false
	}
	return v.Home.inside() && len(v.People) <= mostPeople
}

// Sees reports whether the mist has lifted there. Only there the god can act.
func (v *Village) Sees(p Place) bool { return v.remembers(p, known|glimpsed) }

// Knows reports whether the people have seen this place.
func (v *Village) Knows(p Place) bool { return v.remembers(p, known) }

func (v *Village) remembers(p Place, what int) bool { return v.Mind[p.Y*Width+p.X]&what != 0 }

// Summary says how many there are and what they have stored.
func (v *Village) Summary() string {
	golems := ""
	if n := len(v.Golems); n > 0 {
		golems = textGolems + strconv.Itoa(n)
	}
	return textPeople + strconv.Itoa(len(v.People)) + golems + textStore + strconv.Itoa(v.Store)
}

func (w *World) open(p Place) bool {
	t := w.At(p)
	return t.Ground != Sea && t.Thing != StoneThing && t.Thing != LairThing && t.Fire == 0
}

// route looks for the nearest place that is a goal, and returns the first step to it and
// how many there are. The turn decides which way comes first when several are as long.
func (w *World) route(from Place, turn int, goal func(Place) bool) (step Place, steps int, found bool) {
	return w.search(from, turn, w.open, goal)
}

func (w *World) search(from Place, turn int, open, goal func(Place) bool) (step Place, steps int, found bool) {
	if goal(from) {
		return from, 0, true
	}
	var first, length [Height * Width]int16 // indexes and steps, small because this runs all the time
	var line [Height * Width]int16
	length[from.Y*Width+from.X] = 1
	line[0] = int16(from.Y*Width + from.X)
	for next, end := 0, 1; next < end; next++ {
		at := line[next]
		p := Place{int(at) % Width, int(at) / Width}
		for i := range around {
			n := p.plus(around[(i+turn)%4])
			if !n.inside() || length[n.Y*Width+n.X] > 0 || !open(n) {
				continue
			}
			to := n.Y*Width + n.X
			first[to], length[to] = first[at], length[at]+1
			if p == from {
				first[to] = int16(to)
			}
			if goal(n) {
				return Place{int(first[to]) % Width, int(first[to]) / Width}, int(length[to]) - 1, true
			}
			line[end] = int16(to)
			end++
		}
	}
	return from, 0, false
}

// settle puts the camp near the middle and the spring some way off.
func (w *World) settle() {
	middle := Place{Width / 2, Height / 2}
	free := func(p Place) bool {
		t := w.At(p)
		return t.Ground == Meadow && t.Plant == NoPlant && t.Thing == NoThing && t.Fire == 0
	}
	home, best := middle, 1<<30
	for i := range w.Tiles {
		p := Place{i % Width, i / Width}
		if d := p.far(middle); free(p) && d >= 2 && d < best {
			home, best = p, d
		}
	}
	w.Village = Village{Home: home}
	*w.At(home) = Tile{Ground: Meadow, Wet: shoreWet} // also where a player left no meadow at all
	for i := range w.Tiles {                          // what golems are made of comes from the god
		if (Place{i % Width, i / Width}).far(home) <= shapeNear && w.Tiles[i].Thing == OreThing {
			w.Tiles[i].Thing = NoThing
		}
	}
	for range settlers {
		w.born(childTime)
	}

	spring, best, luck := home, 1<<30, 0.0
	for i := range w.Tiles {
		p := Place{i % Width, i / Width}
		if !free(p) || p == home || p == middle || p.far(home) > 12 {
			continue
		}
		_, steps, found := w.route(home, 0, func(q Place) bool { return q == p })
		if !found {
			continue
		}
		off, l := max(steps-8, 6-steps, 0), w.chance(p, 30) // six to eight steps are right
		if off < best || off == best && l > luck {
			spring, best, luck = p, off, l
		}
	}
	if spring != home {
		w.At(spring).Thing = SpringThing
	}
	for y := range Height { // they came here on foot
		for x := range Width {
			if (Place{x, y}).within(home, arrival) {
				w.Village.Mind[y*Width+x] |= glimpsed
			}
		}
	}
	w.see(home)
	w.news = nil
}

func (w *World) born(age int) *Person {
	v := &w.Village
	p := Person{ID: v.Born, At: v.Home, From: v.Home, Health: full, Age: age, Thirst: 10 + v.Born%6*5, Hunger: 5 + v.Born%6*4}
	v.Born++
	v.People = append(v.People, p)
	return &v.People[len(v.People)-1]
}

// see remembers everything around a place.
func (w *World) see(at Place) {
	v := &w.Village
	for y := max(at.Y-farSight, 0); y <= min(at.Y+farSight, Height-1); y++ {
		for x := max(at.X-farSight, 0); x <= min(at.X+farSight, Width-1); x++ {
			if (Place{x, y}).within(at, farSight) {
				v.Mind[y*Width+x] |= glimpsed
			}
		}
	}
	for y := max(at.Y-sight, 0); y <= min(at.Y+sight, Height-1); y++ {
		for x := max(at.X-sight, 0); x <= min(at.X+sight, Width-1); x++ {
			p := Place{x, y}
			if p.far(at) > sight+1 { // round
				continue
			}
			t, mind := w.At(p), &v.Mind[y*Width+x]
			if t.Thing == SpringThing && *mind&water == 0 {
				w.news = append(w.news, newsSpring)
			}
			*mind = known | glimpsed
			if t.Thing == SpringThing || t.Puddle() {
				*mind |= water
			}
			if t.Fruit > 0 {
				*mind |= food
			}
		}
	}
}

func (w *World) takeNews() string {
	if len(w.news) == 0 {
		return ""
	}
	last := w.news[len(w.news)-1]
	w.news = nil
	return last
}

// sign tells everybody who sees a deed. Who has no urgent need comes to look, but nobody
// leaves a golem half done.
func (w *World) sign(at Place, scary bool) {
	for i := range w.Village.People {
		p := &w.Village.People[i]
		switch d := p.At.far(at); {
		case scary && d <= sight:
			p.scare(at)
		case !scary && d <= signSight && p.Scared == 0 && p.Thirst < urgent && p.Hunger < urgent && !p.Child() && p.Goal != Shape:
			p.Goal, p.Mark, p.Wait = Look, at, 0
		}
	}
}

func (p *Person) scare(from Place) { p.Goal, p.Mark, p.Scared, p.Wait = Flee, from, scareTime, 0 }

// live lets a tick pass for all people.
func (w *World) live() {
	v := &w.Village
	if len(v.People) == 0 {
		return
	}
	for i := range v.People {
		w.act(&v.People[i])
	}
	v.People = slices.DeleteFunc(v.People, func(p Person) bool {
		if p.Health > 0 {
			return false
		}
		cause := newsFallen
		switch {
		case p.Hunger >= full && p.Thirst < full:
			cause = newsHunger
		case w.At(p.At).Fire > 0:
			cause = newsBurnt
		case p.Thirst >= full:
			cause = newsThirst
		}
		w.news = append(w.news, p.name()+cause)
		return true
	})
	if len(v.People) == 0 {
		w.news = append(w.news, newsEnd)
	}
	if v.Store >= birthCost && w.Tick%(2*birthEvery/(2+w.Huts())) == 0 && len(v.People) > 1 && len(v.People) < townPeople+hutPeople*w.Huts() {
		v.Store -= birthCost
		w.news = append(w.news, newsBirth+w.born(0).name())
	}
}

func (w *World) act(p *Person) {
	p.Age++
	if p.Age%thirstEvery == 0 {
		p.Thirst = min(p.Thirst+1, full)
	}
	if p.Age%hungerEvery == 0 {
		p.Hunger = min(p.Hunger+1, full)
	}
	switch {
	case w.At(p.At).Fire > 0:
		p.Health -= 4
	case p.Thirst == full || p.Hunger == full:
		if p.Age%harmEvery == 0 {
			p.Health--
		}
	case p.Age%healEvery == 0:
		p.Health = min(p.Health+1, full)
	}
	p.Scared = max(p.Scared-1, 0)
	if p.Step > 0 {
		p.Step--
		return
	}
	p.From = p.At
	w.see(p.At)
	for i := range 25 { // somebody who sees fire runs
		if at := p.At.plus(Place{i%5 - 2, i/5 - 2}); at.inside() && w.At(at).Fire > 0 && at.far(p.At) <= 2 {
			p.scare(at)
			break
		}
	}
	if p.Wait > 0 {
		p.Wait--
		return
	}
	if next := w.decide(p); next != p.At {
		p.At = next
		p.Long = walkTime
		if w.At(next).Ground == Rock {
			p.Long = climbTime
		}
		p.Step = p.Long - 1
	}
}

// decide returns the next step, or where the person already is.
func (w *World) decide(p *Person) Place {
	m := w.foe(p.At)
	if m == nil && p.Goal == Fight {
		p.Goal = Rest
	}
	switch {
	case p.Scared > 0:
		return w.away(p)
	case m != nil:
		return w.defend(p, m)
	case p.Thirst >= urgent && p.Thirst >= p.Hunger:
		return w.drink(p)
	case p.Hunger >= urgent:
		return w.eat(p)
	case p.Goal == Look:
		step, steps, found := w.route(p.At, p.ID, func(q Place) bool { return q.far(p.Mark) <= 1 })
		if found && steps > 0 {
			return step
		}
		p.Goal, p.Wait = Rest, lookTime
		return p.At
	case p.Thirst >= need:
		return w.drink(p)
	case p.Hunger >= need:
		return w.eat(p)
	}
	return w.work(p)
}

func (w *World) away(p *Person) Place {
	p.Goal = Flee
	best := p.At
	for i := range around {
		n := p.At.plus(around[(i+p.ID)%4])
		if n.inside() && w.open(n) && n.far(p.Mark) > best.far(p.Mark) {
			best = n
		}
	}
	return best
}

func (w *World) drink(p *Person) Place {
	p.Goal = Drink
	v := &w.Village
	step, steps, found := w.route(p.At, p.ID, func(q Place) bool { return v.remembers(q, water) })
	if !found {
		return w.explore(p, w.curiosity()+4)
	}
	if steps > 0 {
		return step
	}
	if t := w.At(p.At); t.Thing != SpringThing {
		t.Wet -= sipWet
	}
	p.Thirst, p.Wait = max(p.Thirst-35, 0), 5
	if p.Thirst > 10 { // another sip
		return p.At
	}
	p.Goal = Rest
	return p.At
}

func (w *World) eat(p *Person) Place {
	p.Goal = Eat
	v := &w.Village
	if p.Fruit { // nobody starves with fruit in the hand
		p.Fruit = false
		p.fed()
		return p.At
	}
	step, steps, found := w.route(p.At, p.ID, func(q Place) bool {
		return v.remembers(q, food) || q == v.Home && v.Store > 0
	})
	switch {
	case !found:
		return w.explore(p, w.curiosity()+4)
	case steps > 0:
		return step
	case p.At == v.Home && v.Store > 0:
		v.Store--
	default:
		w.At(p.At).Fruit--
	}
	p.fed()
	return p.At
}

func (p *Person) fed() { p.Hunger, p.Wait, p.Goal = max(p.Hunger-65, 0), 8, Rest }

// explore goes to the nearest place that nobody has seen, no farther from home than most.
func (w *World) explore(p *Person, most int) Place {
	v := &w.Village
	step, _, found := w.route(p.At, p.ID, func(q Place) bool { return !v.Knows(q) && q.far(v.Home) <= most && !w.danger(q) })
	if found {
		if p.Goal == Rest || p.Goal == Gather {
			p.Goal = Explore
		}
		return step
	}
	return w.stroll(p)
}

// curiosity is how far from the camp they dare to go: farther with every hut and every
// wish that was granted.
func (w *World) curiosity() int { return roam + w.Huts() + w.Village.Faith/4 }

// stroll stays near the camp.
func (w *World) stroll(p *Person) Place {
	v := &w.Village
	if p.At.far(v.Home) > 2 {
		step, _, _ := w.route(p.At, p.ID, func(q Place) bool { return q == v.Home })
		return step
	}
	p.Wait = 10 + int(w.chance(p.At, 40+p.ID)*30)
	if n := p.At.plus(around[int(w.chance(p.At, 80+p.ID)*4)]); n.inside() && w.open(n) {
		return n
	}
	return p.At
}

func (w *World) work(p *Person) Place {
	v := &w.Village
	if p.Fruit {
		p.Goal = Carry
		step, steps, found := w.route(p.At, p.ID, func(q Place) bool { return q == v.Home })
		if found && steps == 0 {
			p.Fruit, p.Goal = false, Rest
			v.Store = min(v.Store+1, storeMost)
		}
		return step
	}
	if p.Goal != Shape {
		p.Goal = Rest
	}
	if p.Child() {
		return w.stroll(p)
	}
	for _, job := range [...]func(*Person) (Place, bool){w.kneel, w.shape, w.build} {
		if next, busy := job(p); busy {
			return next
		}
	}
	p.Goal = Rest
	most := w.curiosity()
	if v.Store < storeMost && p.ID%3 != 0 { // every third one is a scout
		step, steps, found := w.route(p.At, p.ID, func(q Place) bool { return v.remembers(q, food) && q.far(v.Home) <= most })
		if found {
			p.Goal = Gather
			if steps == 0 {
				w.At(p.At).Fruit--
				p.Fruit, p.Wait = true, 5
			}
			return step
		}
	}
	return w.explore(p, most)
}
