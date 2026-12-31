package core

import "testing"

// gods are ways to meet a raid. They act once a second.
var gods = []struct {
	name string
	act  func(w *World, second int)
}{
	{"nobody", func(*World, int) {}},
	{"mud", func(w *World, s int) {
		if r := w.Raid.Robots; len(r) > 0 && s%3 == 0 {
			w.Cast(Water, r[s%len(r)].At)
		}
	}},
	{"ore", func(w *World, s int) {
		if r := w.Raid.Robots; len(r) > 0 && s%3 == 0 {
			if w.Put(Ore, r[s%len(r)].At); r[s%len(r)].At.far(w.Village.Home) < 3 {
				return
			}
		}
	}},
	{"stone", func(w *World, s int) { // a wall on the side of the ship, as soon as it is in sight
		home, ship := w.Village.Home, w.Raid.Ship
		if ship == nil {
			return
		}
		step := home
		for range 4 {
			step, _, _ = w.search(step, 0, w.crushable, func(q Place) bool { return q.far(*ship) <= 1 })
		}
		for _, p := range [...]Place{step, step.plus(around[s%4])} {
			if p.inside() && p.far(home) > 2 && w.At(p).Ground != Sea {
				w.Put(Stone, p)
			}
		}
	}},
	{"golems", func(w *World, s int) { // three stones beside the camp in time
		if s < 3 {
			for _, d := range around[:s+1] {
				if p := w.Village.Home.plus(d); w.At(p).Thing == NoThing {
					w.At(p).Plant = NoPlant
					w.Put(Stone, p)
				}
			}
		}
	}},
	{"quake", func(w *World, s int) {
		if r := w.Raid.Robots; len(r) > 0 && s%3 == 0 {
			w.Cast(Earth, r[s%len(r)].At)
		}
	}},
	{"fire", func(w *World, s int) {
		if r := w.Raid.Robots; len(r) > 0 && s%3 == 0 {
			w.Cast(Fire, r[s%len(r)].At)
		}
	}},
	{"gust", func(w *World, s int) {
		if r := w.Raid.Robots; len(r) > 0 && s%3 == 0 {
			w.Cast(Air, r[s%len(r)].At)
		}
	}},
}

// raid lets the given ship come to a healthy village and returns how it went.
func raid(seed uint64, count int, act func(*World, int)) (people, store, seconds int) {
	w := NewWorld(seed)
	w.Lairs, w.Finds = nil, nil // the ones who come by ship
	for range 3 {
		w.born(childTime)
	}
	w.Village.Store = 8
	for i := range w.Tiles {
		w.see(Place{i % Width, i / Width})
	}
	w.Raid = Raid{Lands: shipSight, Count: count}
	for s := range 400 {
		act(w, s)
		pass(w, 1)
		if w.Outcome == Lost {
			return 0, 0, s - 60
		}
		if w.Raid.Lands > w.Tick+shipSight {
			return len(w.Village.People), w.Village.Store, s - 60
		}
	}
	return len(w.Village.People), w.Village.Store, 340
}

func TestRaids(t *testing.T) {
	seeds := 12
	if *balance {
		seeds = 60
	}
	for _, count := range []int{0, 2, 5} {
		alone := 0.0
		for i, g := range gods {
			people, store, seconds, never := 0.0, 0.0, 0.0, 0
			for seed := range uint64(seeds) {
				p, s, d := raid(seed, count, g.act)
				people, store, seconds = people+float64(p)/float64(seeds), store+float64(s)/float64(seeds), seconds+float64(d)/float64(seeds)
				if d == 340 {
					never++
				}
			}
			t.Logf("%d machines, %-6s: %.1f of 9 live, store %.1f, %3.0f seconds", min(firstRobots+count, mostRobots), g.name, people, store, seconds)
			if never > 0 {
				t.Errorf("%d raids never end", never)
			}
			if i == 0 {
				alone = people
			} else if count == 5 && people < alone-0.3 {
				t.Errorf("%s makes it worse", g.name)
			}
		}
	}
}

func TestShipIsSeenBeforeItLands(t *testing.T) {
	for seed := range uint64(40) {
		w := NewWorld(seed)
		w.Lairs = nil
		w.Raid.Lands = shipSight + 10
		pass(w, 2)
		seconds, inSight := w.Raid.Coming(w.Tick)
		if !inSight || seconds < 58 || w.At(*w.Raid.Ship).Ground != Sea {
			t.Fatalf("seed %d: in sight %v, %d seconds", seed, inSight, seconds)
		}
		if seed%2 == 0 { // the god raises the ground below the ship
			w.Cast(Earth, *w.Raid.Ship)
			w.Step()
			if w.Raid.Ship != nil || w.Raid.Lands < w.Tick+raidEvery-1 {
				t.Fatalf("seed %d: not aground: %+v", seed, w.Raid)
			}
			continue
		}
		pass(w, 60)
		if !w.Raid.Landed || len(w.Raid.Robots) != firstRobots {
			t.Fatalf("seed %d: %+v", seed, w.Raid)
		}
	}
}

// Somebody who raises land around the whole island leaves no sea to come from.
func TestNoSeaNoShip(t *testing.T) {
	w := field(0)
	w.Village.Home = middle
	w.born(childTime)
	w.Raid.Lands = 0
	pass(w, 5)
	if w.Raid.Ship != nil || w.Raid.Lands <= w.Tick {
		t.Errorf("%+v", w.Raid)
	}
}

func TestMachineSmellsOre(t *testing.T) {
	w := field(0)
	w.Village.Home = Place{18, 6}
	ship := Place{0, 0}
	w.At(ship).Ground = Sea
	w.Raid = Raid{Ship: &ship, Landed: true, Robots: []Robot{{At: Place{1, 6}, From: Place{1, 6}, Health: full}}}
	for x := 2; x < 5; x++ {
		w.At(Place{x, 6}).Thing = OreThing
	}
	pass(w, 40)
	if len(w.Raid.Robots) != 0 || w.Raid.Ship != nil {
		t.Errorf("still here with %+v", w.Raid.Robots)
	}
}

func TestMudAndWalls(t *testing.T) {
	steps := func(change func(w *World)) (x, health int) {
		w := field(0)
		w.Village.Home = Place{18, 6}
		ship := Place{0, 0}
		w.At(ship).Ground = Sea
		w.Raid = Raid{Ship: &ship, Landed: true, Robots: []Robot{{At: Place{1, 6}, From: Place{1, 6}, Health: full}}}
		change(w)
		pass(w, 6)
		return w.Raid.Robots[0].At.X, w.Raid.Robots[0].Health
	}
	free, _ := steps(func(*World) {})
	mud, rust := steps(func(w *World) {
		for i := range w.Tiles {
			w.Tiles[i].Wet = fullWet
		}
	})
	wall, worn := steps(func(w *World) {
		for y := range Height {
			w.At(Place{4, y}).Thing = StoneThing
		}
	})
	if mud*2 > free+2 || rust == full {
		t.Errorf("mud: to %d instead of %d with health %d", mud, free, rust)
	}
	if wall >= free || worn == full {
		t.Errorf("a wall: to %d instead of %d with health %d", wall, free, worn)
	}
}
