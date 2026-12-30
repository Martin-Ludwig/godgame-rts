package core

import "strconv"

// Now and then somebody walks to a place and prays for something there. The god may
// grant it or not. Granted wishes let the village grow: a hut, trees, a golem, and out of
// thankfulness a statue that makes everybody braver.

// WishKind is what somebody prays for.
type WishKind uint8

const (
	RainWish  WishKind = iota // for a plant that is too dry
	SeedWish                  // for a tree near the camp
	HutWish                   // stone to build with
	GolemWish                 // ore for a golem
	wishKinds
)

// Wish is what the village wants from the god now.
type Wish struct {
	Kind  WishKind `json:"kind"`
	By    int      `json:"by"` // the person
	At    Place    `json:"at"`
	Until int      `json:"until"` // the tick at which they give up
}

// Site is where the people build something.
type Site struct {
	At   Place `json:"at"`
	Kind Thing `json:"kind"` // what it becomes
	Work int   `json:"work"`
}

// Done is how much of it stands, from 0 to 1.
func (s Site) Done() float32 { return float32(s.Work) / buildTime }

// Huts counts them. The more there are, the sooner a child is born.
func (w *World) Huts() int {
	n := 0
	for _, t := range w.Tiles {
		if t.Thing == HutThing {
			n++
		}
	}
	return n
}

// Praise is how large the statue is, 0 for none.
func (v *Village) Praise() int { return min(v.Faith/statueEvery, mostPraise) }

// courage is what the statue adds to every blow, as long as it stands.
func (w *World) courage() int {
	if !w.has(StatueThing) {
		return 0
	}
	return w.Village.Praise()
}

func (v *Village) person(id int) *Person {
	for i := range v.People {
		if v.People[i].ID == id {
			return &v.People[i]
		}
	}
	return nil
}

// pray lets a tick pass for the wishes.
func (w *World) pray() {
	v := &w.Village
	v.Joy = max(v.Joy-1, 0)
	if v.Site != nil && w.At(v.Site.At).Thing != SiteThing {
		v.Site = nil
	}
	if v.Site == nil && v.Faith >= statueEvery && !w.has(StatueThing) {
		if at, found := w.plot(1, 3); found {
			w.found(at, StatueThing)
		}
	}
	if v.Wish != nil {
		if w.Tick >= v.Wish.Until || v.person(v.Wish.By) == nil || !w.sensible(v.Wish.Kind, v.Wish.At) {
			v.Wish, v.NextWish = nil, w.Tick+wishPause
		}
		return
	}
	if w.Tick < v.NextWish || len(w.Raid.Robots) > 0 {
		return
	}
	v.NextWish = w.Tick + TicksPerSecond // to look again soon
	by := -1
	for i, luck := range v.People {
		if !luck.Child() && luck.Scared == 0 && (by < 0 || w.chance(v.Home, 400+i) > 0.5) {
			by = luck.ID
		}
	}
	if by < 0 {
		return
	}
	start := int(w.chance(v.Home, 420) * float64(wishKinds))
	for i := range int(wishKinds) {
		kind := WishKind((start + i) % int(wishKinds))
		if at, found := w.need(kind); found {
			v.Wish = &Wish{kind, by, at, w.Tick + wishTime}
			w.news = append(w.news, v.person(by).name()+textPrays+kind.String())
			return
		}
	}
}

// need finds a place for a wish, or none if nobody needs that now.
func (w *World) need(kind WishKind) (Place, bool) {
	v := &w.Village
	switch kind {
	case RainWish:
		return w.pick(1, roam)(func(p Place) bool { return w.sensible(kind, p) })
	case SeedWish:
		if w.grove() > enoughTrees {
			return v.Home, false
		}
		return w.plot(2, 5)
	case HutWish:
		if v.Site != nil || w.Huts() >= mostHuts || v.adults() < 3 {
			return v.Home, false
		}
		return w.plot(2, 4)
	case GolemWish:
		if w.Raid.Count == 0 && w.Raid.Ship == nil || !v.room() || v.Store < shapeCost {
			return v.Home, false
		}
		return w.plot(1, shapeNear)
	}
	return v.Home, false
}

// grove counts the trees around the camp.
func (w *World) grove() int {
	trees := 0
	for i, t := range w.Tiles {
		if t.Plant == Tree && (Place{i % Width, i / Width}).far(w.Village.Home) <= roam {
			trees++
		}
	}
	return trees
}

// sensible reports whether a wish can still be granted at its place.
func (w *World) sensible(kind WishKind, p Place) bool {
	t := w.At(p)
	if kind == RainWish {
		return t.Plant != NoPlant && !t.Damp() && t.Fire == 0
	}
	return w.free(p)
}

func (w *World) free(p Place) bool {
	t := w.At(p)
	return t.Ground == Meadow && t.Plant == NoPlant && t.Thing == NoThing && t.Fire == 0 && p != w.Village.Home
}

// garden is the free place closest to the camp, where the hand begins.
func (w *World) garden() Place {
	home := w.Village.Home
	best := home
	for i := range w.Tiles {
		if p := (Place{i % Width, i / Width}); w.free(p) && (best == home || p.far(home) < best.far(home)) {
			best = p
		}
	}
	return best
}

// plot finds free land that far from the camp.
func (w *World) plot(least, most int) (Place, bool) {
	return w.pick(least, most)(w.free)
}

// pick chooses one of the known places at some distance from the camp by chance.
func (w *World) pick(least, most int) func(fits func(Place) bool) (Place, bool) {
	return func(fits func(Place) bool) (Place, bool) {
		v := &w.Village
		best, luck := v.Home, -1.0
		for i := range w.Tiles {
			p := Place{i % Width, i / Width}
			if d := p.far(v.Home); d < least || d > most || !v.Knows(p) || !fits(p) {
				continue
			}
			if l := w.chance(p, 430); l > luck {
				best, luck = p, l
			}
		}
		if luck < 0 {
			return best, false
		}
		_, _, found := w.route(v.Home, 0, func(q Place) bool { return q.far(best) <= 1 })
		return best, found
	}
}

// grant looks whether the last deed was what somebody prayed for.
func (w *World) grant() bool {
	v := &w.Village
	if v.Wish == nil {
		return false
	}
	at := v.Wish.At
	t := w.At(at)
	switch v.Wish.Kind {
	case RainWish:
		if !t.Damp() || t.Plant == NoPlant {
			return false
		}
	case SeedWish:
		if t.Plant == NoPlant {
			return false
		}
	case HutWish:
		if t.Thing != StoneThing {
			return false
		}
		t.Thing = NoThing
		w.found(at, HutThing)
	case GolemWish:
		if t.Thing != StoneThing && t.Thing != OreThing {
			return false
		}
	}
	before := v.Praise()
	v.Faith++
	v.Joy = joyTime
	v.Wish, v.NextWish = nil, w.Tick+wishPause
	if v.Praise() > before && before > 0 {
		w.news = append(w.news, newsStatueGrows)
	}
	for i := range v.People {
		v.People[i].Health = min(v.People[i].Health+wishHeals, full)
	}
	return true
}

func (w *World) has(thing Thing) bool {
	for _, t := range w.Tiles {
		if t.Thing == thing {
			return true
		}
	}
	return false
}

func (w *World) found(at Place, kind Thing) {
	w.At(at).Thing = SiteThing
	w.Village.Site = &Site{At: at, Kind: kind}
}

// build lets somebody work at the site, no more than two at once.
func (w *World) build(p *Person) (next Place, busy bool) {
	v := &w.Village
	if v.Site == nil {
		return p.At, false
	}
	others := 0
	for i := range v.People {
		if q := &v.People[i]; q.ID != p.ID && q.Goal == Build {
			others++
		}
	}
	if others >= 2 {
		return p.At, false
	}
	step, steps, found := w.route(p.At, p.ID, func(q Place) bool { return q != v.Site.At && q.far(v.Site.At) <= 1 })
	if !found {
		return p.At, false
	}
	p.Goal = Build
	if steps > 0 {
		return step, true
	}
	if v.Site.Work++; v.Site.Work >= buildTime {
		w.At(v.Site.At).Thing = v.Site.Kind
		w.news = append(w.news, map[Thing]string{HutThing: newsHut, StatueThing: newsStatue}[v.Site.Kind])
		v.Site, v.Joy, p.Goal = nil, joyTime, Rest
	}
	return p.At, true
}

// kneel lets the one who prays wait at the place of the wish.
func (w *World) kneel(p *Person) (next Place, busy bool) {
	wish := w.Village.Wish
	if wish == nil || wish.By != p.ID {
		return p.At, false
	}
	step, _, found := w.route(p.At, p.ID, func(q Place) bool { return q.far(wish.At) == 1 })
	if !found {
		return p.At, false
	}
	p.Goal = Pray
	return step, true
}

// trample destroys what the people have built where a machine walks.
func (w *World) trample(p Place) {
	switch t := w.At(p); t.Thing {
	case HutThing:
		w.news = append(w.news, newsHutLost)
		fallthrough
	case SiteThing:
		t.Thing = NoThing
	}
}

// Thanks says how many wishes were granted and how many huts stand.
func (w *World) Thanks() string {
	return textGranted + strconv.Itoa(w.Village.Faith) + textHuts + strconv.Itoa(w.Huts())
}
