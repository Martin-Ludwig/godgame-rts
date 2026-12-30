package core

import (
	"slices"
	"strconv"
)

// The machine people have no god. Now and then a ship of theirs comes for food and ore.
// The god sees it long before the people do. What slows, lures or breaks a machine is
// the same as everywhere: mud, stone, ore, fire and the ground itself.

// Raid is what the machine people are doing.
type Raid struct {
	Lands  int     `json:"lands"` // the tick in which the next ship lands
	Ship   *Place  `json:"ship,omitempty"`
	Landed bool    `json:"landed,omitempty"`
	Count  int     `json:"count"` // ships so far
	Robots []Robot `json:"robots,omitempty"`
	Broken int     `json:"broken,omitempty"` // machines the great power has lost
	Trust  int     `json:"trust,omitempty"`  // machines that left with nothing but ore
}

// Duty is what a machine is doing.
type Duty uint8

const (
	March Duty = iota
	Mine
	Loot
	Hunt
	Leave
	Lurk
)

// Beast is what kind of enemy somebody is.
type Beast uint8

const (
	Machine Beast = iota
	Orc
	Wolf
)

// Robot is one machine, or another enemy.
type Robot struct {
	Kind   Beast `json:"kind,omitempty"`
	ID     int   `json:"id"`
	At     Place `json:"at"`
	From   Place `json:"from"`
	Step   int   `json:"step"`
	Long   int   `json:"long"`
	Wait   int   `json:"wait"`
	Health int   `json:"health"`
	Age    int   `json:"age"`
	Ore    int   `json:"ore,omitempty"`
	Fruit  int   `json:"fruit,omitempty"`
	Duty   Duty  `json:"duty"`
}

func (r Robot) describe() string {
	return r.Kind.String() + " " + r.Duty.String() + ", " + strconv.Itoa(100*r.Health/r.Full()) + "%"
}

// Full is its health when nothing has hurt it.
func (r Robot) Full() int {
	for kind, beast := range beastOf {
		if beast == r.Kind {
			return beastHealth[kind]
		}
	}
	return full
}

// Slowed reports whether it is stuck in the mud.
func (r Robot) Slowed(w *World) bool { return w.At(r.At).Wet > burnWet }

func (r *Raid) valid() bool {
	for _, m := range r.Robots {
		if !m.At.inside() || !m.From.inside() || m.Duty > Lurk {
			return false
		}
	}
	return r.Ship == nil || r.Ship.inside()
}

// Coming returns the seconds until a ship lands that is already in sight.
func (r *Raid) Coming(tick int) (seconds int, inSight bool) {
	return (r.Lands - tick + TicksPerSecond - 1) / TicksPerSecond, r.Ship != nil && !r.Landed
}

// attack lets a tick pass for the machines.
func (w *World) attack() {
	r := &w.Raid
	if w.Outcome != Open {
		return
	}
	switch {
	case r.Ship == nil && w.Tick >= r.Lands-shipSight:
		w.sight()
	case r.Ship != nil && w.At(*r.Ship).Ground != Sea && !w.Overland() && !r.Landed: // the god raised the ground below it
		w.end(newsAground)
	case r.Ship != nil && !r.Landed && w.Tick >= r.Lands:
		w.land()
	}
	if w.Tick%healEvery == 0 && len(r.Robots) == 0 {
		w.Village.Harm = max(w.Village.Harm-1, 0)
	}
	if !r.Landed {
		w.judge()
		return
	}
	for i := range r.Robots {
		w.drive(&r.Robots[i])
	}
	r.Robots = slices.DeleteFunc(r.Robots, func(m Robot) bool {
		if m.Health <= 0 {
			r.Broken++
			r.Trust = max(r.Trust-1, 0)
			w.news = append(w.news, newsBroken+strconv.Itoa(max(machines-r.Broken, 0)))
			t := w.At(m.At)
			if m.Ore > 0 && t.Thing == NoThing && t.Plant == NoPlant && t.Ground != Sea { // it drops what it took
				t.Thing = OreThing
			}
			return true
		}
		if m.Duty != Leave || m.Step > 0 || m.At.far(*r.Ship) > 1 {
			return false
		}
		if m.Ore >= robotLoad {
			r.Trust++
			w.news = append(w.news, newsTrust+strconv.Itoa(r.Trust)+textOf+strconv.Itoa(peaceTrust))
		}
		return true
	})
	if len(r.Robots) == 0 {
		w.end(newsOver)
	}
	w.judge()
}

// Outcome is how the story ends.
type Outcome uint8

const (
	Open  Outcome = iota
	War           // the great power has no machines left
	Peace         // it has learned that asking brings more than taking
	Lost          // nobody lives any more
)

func (w *World) judge() {
	switch r := &w.Raid; {
	case w.Village.Born > 0 && (len(w.Village.People) == 0 || w.Village.Harm >= full):
		w.Outcome = Lost
	case r.Trust >= peaceTrust:
		w.Outcome = Peace
	case r.Broken >= machines || w.Fallen:
		w.Outcome = War
	default:
		return
	}
	w.Raid.Ship, w.Raid.Robots, w.Raid.Landed = nil, nil, false
}

// Progress says how close both ways to win are.
func (w *World) Progress() []string {
	return []string{
		w.Thanks(),
		textWar + strconv.Itoa(max(machines-w.Raid.Broken, 0)) + textOf + strconv.Itoa(machines) + textLeft,
		textPeace + strconv.Itoa(w.Raid.Trust) + textOf + strconv.Itoa(peaceTrust),
	}
}

func (w *World) end(news string) {
	w.news = append(w.news, news)
	w.wait()
}

// wait sets the time of the next ship. What both sides think of each other stays.
func (w *World) wait() {
	r := &w.Raid
	*r = Raid{Lands: w.Tick + raidEvery, Count: r.Count, Broken: r.Broken, Trust: r.Trust}
}

// sight brings a ship to a shore from which machines can walk to the camp.
func (w *World) sight() {
	r, best := &w.Raid, -1.0
	walk := w.reach(w.Village.Home)
	lands := func(p Place) bool {
		for _, d := range around {
			if n := p.plus(d); n.inside() && walk[n.Y*Width+n.X] > 0 {
				return true
			}
		}
		return false
	}
	f := w.fortress()
	if f != nil && lands(f.At) { // on foot
		at := f.At
		r.Ship, best = &at, 1<<30
	}
	for i, t := range w.Tiles {
		p := Place{i % Width, i / Width}
		if best == 1<<30 || t.Ground != Sea || p.far(w.Village.Home) > shipFar || !lands(p) {
			continue
		}
		if d := float64(p.far(w.Village.Home)) + w.chance(p, 50)*6; d > best {
			r.Ship, best = &p, d
		}
	}
	if r.Ship == nil || len(w.Village.People) == 0 { // nowhere to land, or nothing to take
		w.wait()
		return
	}
	r.Lands = max(r.Lands, w.Tick+shipSight)
	if best == 1<<30 {
		w.news = append(w.news, newsMarch)
	} else {
		w.news = append(w.news, newsShip)
	}
}

// beach is the land beside a ship from which the camp can be reached, stones do not
// count. It returns the ship itself if there is none.
func (w *World) beach(ship Place) Place {
	for _, d := range around {
		n := ship.plus(d)
		if !n.inside() || !w.crushable(n) {
			continue
		}
		if _, _, found := w.search(n, 0, w.crushable, func(q Place) bool { return q == w.Village.Home }); found {
			return n
		}
	}
	return ship
}

func (w *World) crushable(p Place) bool {
	t := w.At(p)
	return t.Ground != Sea && t.Fire == 0 && t.Thing != LairThing
}

func (w *World) land() {
	r := &w.Raid
	at := w.beach(*r.Ship)
	if at == *r.Ship {
		w.end(newsNoBeach)
		return
	}
	r.Landed = true
	_, far, _ := w.search(at, 0, w.crushable, func(q Place) bool { return q == w.Village.Home })
	for i := range min(firstRobots+r.Count, mostRobots, machines-r.Broken) {
		r.Robots = append(r.Robots, Robot{ID: i, At: at, From: at, Health: full, Wait: i * 12, Age: -2 * robotTime * far})
	}
	r.Count++
	if w.Overland() {
		w.news = append(w.news, newsLeft)
	} else {
		w.news = append(w.news, newsLanded)
	}
}

func (w *World) drive(m *Robot) {
	m.Age++
	t := w.At(m.At)
	switch {
	case t.Fire > 0:
		m.Health -= 2
	case t.Puddle() && m.Age%3 == 0, t.Wet > burnWet && m.Age%6 == 0:
		m.Health-- // rust
	}
	if m.Step > 0 {
		m.Step--
		return
	}
	m.From = m.At
	if m.Wait > 0 {
		m.Wait--
		return
	}
	next := w.command(m)
	if next == m.At {
		return
	}
	if n := w.At(next); n.Thing == StoneThing { // a wall only holds it up
		n.Thing, m.Wait, m.Health = NoThing, crushTime, m.Health-crushHarm
		return
	}
	m.Long = robotTime
	if w.At(next).Ground == Rock {
		m.Long *= 2
	}
	if w.At(next).Wet > burnWet || t.Wet > burnWet {
		m.Long *= 3
	}
	m.At, m.Step = next, m.Long-1
	w.trample(next)
}

// command decides the next step of a machine. It is simple: ore first, then the camp.
func (w *World) command(m *Robot) Place {
	v := &w.Village
	if m.Ore+m.Fruit >= robotLoad || m.Age > robotPatience {
		m.Duty = Leave
	}
	if m.Duty != Leave {
		for i := range v.Golems { // the largest first
			if g := &v.Golems[i]; g.At.far(m.At) <= 1 {
				g.Health, m.Wait, m.Duty = g.Health-robotHit/2, robotBeat, Hunt
				return m.At
			}
		}
		for i := range v.People { // whoever stands in the way is hit
			if p := &v.People[i]; p.At.far(m.At) <= 1 {
				p.Health, m.Wait = p.Health-robotHit, robotBeat
				m.Duty = Hunt
				return m.At
			}
		}
	}
	to := func(goal func(Place) bool) (Place, int, bool) { // straight on, through every wall
		return w.search(m.At, m.ID, w.crushable, goal)
	}
	if m.Duty == Leave {
		step, _, found := to(func(q Place) bool { return q.far(*w.Raid.Ship) <= 1 })
		if !found {
			m.Health-- // cut off from the ship it runs down
		}
		return step
	}
	step, steps, found := to(func(q Place) bool { return w.At(q).Thing == OreThing && q.far(m.At) <= oreSmell })
	if found {
		m.Duty = Mine
		if steps == 0 {
			w.At(m.At).Thing = NoThing
			m.Ore++
			m.Wait = mineTime
		}
		return step
	}
	m.Duty = March
	if m.At == v.Home {
		if v.Store > 0 {
			m.Duty = Loot
			v.Store--
			m.Fruit++
			m.Wait = lootTime
			return m.At
		}
		if v.Harm == 0 {
			w.news = append(w.news, newsCamp)
		}
		m.Duty = Loot // nothing to take: it tears down the tents, and soon gives up
		v.Harm += campHit
		m.Age += robotPatience / 8
		m.Wait = lootTime
		return m.At
	}
	step, _, _ = to(func(q Place) bool { return q == v.Home })
	return step
}

// quake shakes the machines around a place where the god raises the ground.
func (w *World) quake(at Place) {
	w.foes(func(m *Robot) {
		if m.At.far(at) <= 1 {
			m.Wait, m.Health = quakeTime, m.Health-5
		}
	})
}

// foe returns the nearest machine that somebody can see from here.
func (w *World) foe(at Place) *Robot {
	var near *Robot
	w.foes(func(m *Robot) {
		if d := m.At.far(at); d <= foeSight && (near == nil || d < near.At.far(at)) {
			near = m
		}
	})
	return near
}

// defend decides what somebody does who sees a machine. Together they are brave, alone
// and hurt they are not.
func (w *World) defend(p *Person, m *Robot) Place {
	friends := 0
	for _, q := range w.Village.People {
		if !q.Child() && q.At.far(p.At) <= foeSight {
			friends++
		}
	}
	if p.Child() || p.Health < 40 || friends < 2 {
		p.Mark = m.At
		return w.away(p)
	}
	p.Goal = Fight
	if m.At.far(p.At) <= 1 {
		m.Health, p.Wait = m.Health-personHit-w.courage(), personBeat
		return p.At
	}
	step, _, _ := w.route(p.At, p.ID, func(q Place) bool { return q.far(m.At) <= 1 })
	return step
}
