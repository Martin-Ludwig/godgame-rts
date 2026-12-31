package core

import "strconv"

// The enemies live on the map: wolves in their dens, orcs who serve the elves, and far
// away the fortress from which the machines come. Whoever walks too close is chased.
// Awakened golems of ore march against a lair by themselves once somebody has seen it.

// LairKind says who lives there.
type LairKind uint8

const (
	WolfDen LairKind = iota
	OrcCamp
	Fortress
	lairKinds
)

// Lair is a home of enemies.
type Lair struct {
	Kind   LairKind `json:"kind"`
	At     Place    `json:"at"`
	Health int      `json:"health"`
	Found  bool     `json:"found,omitempty"`
	Beasts []Robot  `json:"beasts,omitempty"`
	Next   int      `json:"next"`           // the tick in which one more appears
	Shaken int      `json:"shaken"`         // until then the god does no more harm
	Born   int      `json:"born,omitempty"` // how many there have ever been
}

// FindKind is something to discover.
type FindKind uint8

const (
	Strays FindKind = iota // people who have lost their way
	Ruin                   // with food in it
	Relic                  // tells of the god
	findKinds
)

// Find waits until somebody sees it.
type Find struct {
	Kind FindKind `json:"kind"`
	At   Place    `json:"at"`
}

// reach returns for every tile how many steps it is away, 0 where nobody can walk to.
func (w *World) reach(from Place) *[Height * Width]int {
	length := new([Height * Width]int)
	length[from.Y*Width+from.X] = 1
	for line := []Place{from}; len(line) > 0; line = line[1:] {
		p := line[0]
		for _, d := range around {
			n := p.plus(d)
			if !n.inside() || length[n.Y*Width+n.X] > 0 || w.At(n).Ground == Sea || w.At(n).Thing == LairThing {
				continue
			}
			length[n.Y*Width+n.X] = length[p.Y*Width+p.X] + 1
			line = append(line, n)
		}
	}
	return length
}

// connect lays sand banks through the sea until one can walk to nearly all of the land.
func (w *World) connect() {
	for range 30 {
		walk := w.reach(w.Village.Home)
		land, near := 0, 0
		var from [Height * Width]int
		var line []Place
		for i, t := range w.Tiles {
			from[i] = -1
			if t.Ground != Sea {
				land++
			}
			if walk[i] > 0 {
				near++
				from[i] = i
				line = append(line, Place{i % Width, i / Width})
			}
		}
		if near*10 >= land*9 {
			return
		}
		for ; len(line) > 0; line = line[1:] {
			p := line[0]
			if at := p.Y*Width + p.X; walk[at] == 0 && w.At(p).Ground != Sea { // the next shore
				for i := from[at]; w.Tiles[i].Ground == Sea; i = from[i] {
					w.Tiles[i].Ground = Sand
				}
				break
			}
			for _, d := range around {
				if n := p.plus(d); n.inside() && from[n.Y*Width+n.X] < 0 {
					from[n.Y*Width+n.X] = p.Y*Width + p.X
					line = append(line, n)
				}
			}
		}
	}
}

// populate spreads enemies, springs and things to discover over the land.
func (w *World) populate() {
	home := w.Village.Home
	walk := w.reach(home)
	taken := []Place{home}
	spot := func(salt, least, most, apart int) (Place, bool) {
		best, luck := home, -1.0
		for i, steps := range walk {
			p := Place{i % Width, i / Width}
			t := &w.Tiles[i]
			if steps <= least || steps > most+1 || t.Ground == Rock || t.Thing != NoThing || w.Village.Sees(p) {
				continue
			}
			l := w.chance(p, 600+salt)
			for _, q := range taken {
				if p.far(q) < apart {
					l = -1
				}
			}
			if l > luck {
				best, luck = p, l
			}
		}
		if luck < 0 {
			return best, false
		}
		taken = append(taken, best)
		return best, true
	}
	farthest := 0
	for _, steps := range walk {
		farthest = max(farthest, steps-1)
	}
	lair := func(kind LairKind, salt, least, most int) {
		at, found := spot(salt, least, most, 9)
		if !found {
			return
		}
		*w.At(at) = Tile{Ground: w.At(at).Ground, Wet: w.At(at).Wet, Thing: LairThing}
		l := Lair{Kind: kind, At: at, Health: full}
		for range mostBeasts[kind] {
			w.whelp(&l)
		}
		w.Lairs = append(w.Lairs, l)
	}
	w.Lairs, w.Finds = nil, nil
	lair(Fortress, 0, max(farthest-12, 20), farthest)
	lair(OrcCamp, 1, 17, 30)
	lair(OrcCamp, 2, 24, 45)
	lair(WolfDen, 3, 11, 17)
	lair(WolfDen, 4, 15, 28)
	lair(WolfDen, 5, 22, 40)
	for i, kind := range [...]FindKind{Strays, Ruin, Relic, Strays, Ruin, Relic, Strays, Ruin, Ruin, Relic} {
		if at, found := spot(10+i, 8+2*i, 16+4*i, 5); found {
			t := w.At(at)
			t.Plant, t.Fruit, t.Age = NoPlant, 0, 0
			w.Finds = append(w.Finds, Find{kind, at})
			if kind != Strays {
				t.Thing = RuinThing
			}
		}
	}
	for i := range 8 {
		if at, found := spot(30+i, 12, 1000, 5); found && w.At(at).Ground == Meadow {
			*w.At(at) = Tile{Ground: Meadow, Wet: shoreWet, Thing: SpringThing}
		}
	}
}

func (w *World) whelp(l *Lair) {
	l.Beasts = append(l.Beasts, Robot{ID: l.Born, Kind: beastOf[l.Kind], At: l.At, From: l.At, Health: beastHealth[l.Kind], Wait: 10 * len(l.Beasts)})
	l.Born++
}

// lurk lets a tick pass for the lairs and looks what has been discovered.
func (w *World) lurk() {
	v := &w.Village
	for i := range w.Lairs {
		l := &w.Lairs[i]
		if !l.Found && v.Sees(l.At) {
			l.Found = true
			w.news = append(w.news, newsLair[l.Kind])
		}
		for j := range l.Beasts {
			w.prowl(l, &l.Beasts[j])
		}
		kept := l.Beasts[:0]
		for _, b := range l.Beasts {
			if b.Health > 0 {
				kept = append(kept, b)
			}
		}
		l.Beasts = kept
		if len(l.Beasts) < mostBeasts[l.Kind] && w.Tick >= l.Next {
			if l.Next > 0 {
				w.whelp(l)
			}
			l.Next = w.Tick + whelpTime
		}
	}
	for i := 0; i < len(w.Lairs); i++ {
		l := w.Lairs[i]
		if l.Health > 0 {
			continue
		}
		w.At(l.At).Thing = RuinThing
		w.news = append(w.news, newsFell[l.Kind])
		v.Store = min(v.Store+lairStore, storeMost)
		v.Joy = joyTime
		w.Fallen = w.Fallen || l.Kind == Fortress
		w.Lairs = append(w.Lairs[:i:i], w.Lairs[i+1:]...)
		i--
	}
	for i := 0; i < len(w.Finds); i++ {
		f := w.Finds[i]
		if !v.Knows(f.At) || len(v.People) == 0 {
			continue
		}
		w.Finds = append(w.Finds[:i:i], w.Finds[i+1:]...)
		i--
		v.Joy = joyTime
		switch f.Kind {
		case Strays:
			for range 2 {
				if len(v.People) < mostPeople {
					p := w.born(childTime)
					p.At, p.From = f.At, f.At
				}
			}
		case Ruin:
			v.Store = min(v.Store+ruinStore, storeMost)
		case Relic:
			v.Faith += statueEvery
		}
		w.news = append(w.news, newsFind[f.Kind])
	}
}

// prowl lets a tick pass for one enemy at a lair.
func (w *World) prowl(l *Lair, b *Robot) {
	b.Age++
	t := w.At(b.At)
	if t.Fire > 0 {
		b.Health -= 2
	} else if b.Kind == Machine && t.Puddle() && b.Age%3 == 0 {
		b.Health--
	}
	if b.Step > 0 {
		b.Step--
		return
	}
	b.From = b.At
	if b.Wait > 0 {
		b.Wait--
		return
	}
	next := w.hunt(l, b)
	if next == b.At {
		return
	}
	b.Long = beastTime[l.Kind]
	if w.At(next).Ground == Rock || w.At(next).Wet > burnWet {
		b.Long *= 2
	}
	b.At, b.Step = next, b.Long-1
}

// hunt decides the next step: after whoever is too close to the lair, or around it.
func (w *World) hunt(l *Lair, b *Robot) Place {
	v := &w.Village
	var prey *Place
	var life *int
	near := beastSight + 1
	look := func(at *Place, health *int) {
		if d := at.far(b.At); d < near && at.far(l.At) <= beastReach[l.Kind] {
			prey, life, near = at, health, d
		}
	}
	for i := range v.People {
		look(&v.People[i].At, &v.People[i].Health)
	}
	for i := range v.Golems {
		look(&v.Golems[i].At, &v.Golems[i].Health)
	}
	if prey != nil && near <= 1 {
		b.Duty, b.Wait = Hunt, robotBeat
		*life -= beastHit[l.Kind]
		return b.At
	}
	if prey != nil {
		if step, _, found := w.route(b.At, b.ID, func(q Place) bool { return q.far(*prey) <= 1 }); found {
			b.Duty = Hunt
			return step
		}
	}
	b.Duty = Lurk
	b.Wait = 10 + int(w.chance(b.At, 700+b.ID)*40)
	n := b.At.plus(around[int(w.chance(b.At, 740+b.ID)*4)])
	if !n.inside() || !w.open(n) || n.far(l.At) > 3 && n.far(l.At) > b.At.far(l.At) {
		return b.At
	}
	return n
}

// foes calls back for every machine and every beast.
func (w *World) foes(do func(*Robot)) {
	for i := range w.Raid.Robots {
		do(&w.Raid.Robots[i])
	}
	for i := range w.Lairs {
		for j := range w.Lairs[i].Beasts {
			do(&w.Lairs[i].Beasts[j])
		}
	}
}

func (w *World) lairAt(p Place) *Lair {
	for i := range w.Lairs {
		if w.Lairs[i].At == p {
			return &w.Lairs[i]
		}
	}
	return nil
}

// shake lets the god harm a lair, but not all the time.
func (w *World) shake(at Place, harm int) bool {
	l := w.lairAt(at)
	if l == nil {
		return false
	}
	if w.Tick >= l.Shaken {
		if l.Kind == Fortress {
			harm /= 3
		}
		l.Health -= harm
		if harm > 0 {
			w.mark(at, HarmMark, "-"+strconv.Itoa(harm))
		}
		l.Shaken = w.Tick + shakeTime
	}
	return true
}

// Seen says how much of the world is known.
func (w *World) Seen() string {
	n := 0
	for i := range w.Tiles {
		if w.Village.Sees(Place{i % Width, i / Width}) {
			n++
		}
	}
	return textSeen + strconv.Itoa(100*n/len(w.Tiles)) + "%"
}

// danger reports whether a place is too close to a lair that the people know.
func (w *World) danger(p Place) bool {
	for i := range w.Lairs {
		if l := &w.Lairs[i]; l.Found && p.far(l.At) <= beastReach[l.Kind] {
			return true
		}
	}
	return false
}

// campaign is the lair against which the golems of ore march, the weakest first. They
// stay at home while machines are on their way, and while they are too few.
func (w *World) campaign() *Lair {
	if len(w.Raid.Robots) > 0 || w.Raid.Ship != nil {
		return nil
	}
	fit := 0
	for _, g := range w.Village.Golems {
		if g.Clay == OfOre && g.Health > golemTired {
			fit++
		}
	}
	var best *Lair
	for i := range w.Lairs {
		l := &w.Lairs[i]
		if l.Found && fit >= golemsAgainst[l.Kind] && (best == nil || l.Kind < best.Kind ||
			l.Kind == best.Kind && l.At.far(w.Village.Home) < best.At.far(w.Village.Home)) {
			best = l
		}
	}
	return best
}

// fortress is the home of the machines, nil once it has fallen.
func (w *World) fortress() *Lair {
	for i := range w.Lairs {
		if w.Lairs[i].Kind == Fortress {
			return &w.Lairs[i]
		}
	}
	return nil
}

// Overland reports whether the machines come on foot instead of by ship.
func (w *World) Overland() bool {
	return w.Raid.Ship != nil && w.lairAt(*w.Raid.Ship) != nil
}
