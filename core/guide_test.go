package core

import "testing"

// raider puts one machine on a field, 14 tiles from the camp.
func raider() (*World, *Robot) {
	w := field(0)
	w.Village.Home = Place{18, 6}
	ship := Place{0, 0}
	w.At(ship).Ground = Sea
	at := Place{4, 6}
	w.Raid = Raid{Ship: &ship, Landed: true, Robots: []Robot{{At: at, From: at, Health: full}}}
	return w, &w.Raid.Robots[0]
}

// workshop is a camp with six adults and a full store.
func workshop() *World {
	w, p := camp()
	for range 5 {
		w.born(childTime)
	}
	w.Village.Store = storeMost
	w.Village.NextWish = 1 << 30
	w.see(p.At)
	return w
}

// proofs play every combination of the guide.
var proofs = map[string]func() bool{
	"Baum": func() bool {
		w := field(0)
		w.Cast(Water, middle)
		w.Cast(Water, middle)
		w.Put(Seed, middle)
		pass(w, 30)
		return w.At(middle).Plant == Tree
	},
	"Wasserstelle": func() bool {
		w := field(0)
		w.Cast(Water, middle)
		once := w.At(middle).Puddle()
		w.Cast(Water, middle)
		return !once && w.At(middle).Puddle()
	},
	"Neues Land": func() bool {
		w := field(0)
		w.At(middle).Ground = Sea
		w.Put(Soil, middle)
		sand := w.At(middle).Ground == Sand
		w.Put(Soil, middle)
		return sand && w.At(middle).Ground == Meadow
	},
	"Wiese auf Fels": func() bool {
		w := field(0)
		ore := middle.plus(Place{1, 0})
		w.At(middle).Ground, w.At(ore).Ground, w.At(ore).Thing = Rock, Rock, OreThing
		w.Put(Soil, middle)
		w.Put(Soil, ore)
		return w.At(middle).Ground == Meadow && w.At(ore).Ground == Rock
	},
	"Land heben": func() bool {
		w := field(0)
		w.At(middle).Ground = Sea
		for _, g := range []Ground{Sand, Meadow, Rock, Rock} {
			if w.Cast(Earth, middle); w.At(middle).Ground != g {
				return false
			}
		}
		return climbTime == 2*walkTime
	},
	"Waldbrand": func() bool {
		w := field(0)
		w.At(middle).Plant, w.At(middle).Wet = Tree, fullWet
		w.Cast(Fire, middle)
		return w.At(middle).Fire > 0
	},
	"Feuerball": func() bool {
		w, m := raider()
		w.Cast(Fire, m.At)
		first := m.Health
		pass(w, 1)
		return first == full-fireHarm && m.Health < first
	},
	"Feuer lenken": func() bool {
		w := field(0)
		for x := 28; x < 36; x++ {
			w.At(Place{x, 18}).Plant = Tree
		}
		w.Cast(Fire, middle)
		w.Cast(Air, middle)
		return w.Wind == East && w.At(Place{32, 18}).Fire > 0 && w.At(Place{33, 18}).Fire == 0 && w.At(Place{29, 18}).Fire == 0 &&
			w.Gust(Place{0, 9}) == South
	},
	"Windstoß": func() bool {
		w, m := raider() // the camp lies in the east
		at := m.At
		w.Cast(Air, m.At.plus(Place{3, 0}))
		far := m.At.X == at.X-2
		pass(w, 1)
		return far && m.At.X == at.X-2 && m.Health < full
	},
	"Nebel wegblasen": func() bool {
		w, p := camp()
		w.see(p.At)
		at, far := p.At.plus(Place{2, 0}), p.At.plus(Place{8, 0})
		before := w.Village.Sees(far)
		w.Cast(Air, at)
		return !before && w.Village.Sees(far) && !w.Village.Sees(far.plus(Place{1, 0}))
	},
	"Feuer löschen": func() bool {
		w := field(0)
		beside := middle.plus(Place{1, 1})
		w.At(beside).Plant = Tree
		w.Cast(Fire, beside)
		burns := w.At(beside).Fire > 0
		w.Cast(Water, middle)
		return burns && w.At(beside).Fire == 0
	},
	"Wald säen": func() bool {
		w := field(40)
		w.At(middle).Plant, w.At(middle).Age = Tree, seedEvery-5
		w.Cast(Air, middle)
		pass(w, 1)
		return w.At(middle.plus(around[0])).Plant == SeedPlant
	},
	"Wolken lenken": func() bool {
		w := field(0)
		w.Village.Home = middle
		w.Cloud = &Cloud{X: middle.X * cloudSteps, Y: (middle.Y - 5) * cloudSteps, Drift: East}
		w.Cast(Air, middle.plus(Place{0, 3}))
		pass(w, 1)
		return w.Wind == South && w.Cloud.Y == (middle.Y-5)*cloudSteps+3*TicksPerSecond
	},
	"Gewitter lenken": func() bool {
		w, m := raider()
		m.Wait = 100
		w.strike(m.At)
		hit := m.Health < full
		w.Lairs = []Lair{{Kind: WolfDen, At: middle, Health: full}}
		w.strike(middle)
		w.At(Place{9, 9}).Plant = Tree
		w.strike(Place{9, 9})
		return hit && w.Lairs[0].Health < full && w.At(Place{9, 9}).Fire > 0
	},
	"Steingolem": func() bool {
		w := workshop()
		w.Village.NextWish = 1 << 30
		w.Put(Stone, w.Village.Home.plus(Place{2, 0}))
		pass(w, 20)
		g := w.Village.Golems
		return len(g) == 1 && g[0].Clay == OfStone && shapeCost == 3 && peoplePerGolem == 3 && shapeNear == 3
	},
	"Erzgolem": func() bool {
		w := workshop()
		w.Put(Ore, w.Village.Home.plus(Place{2, 0}))
		pass(w, 20)
		g := w.Village.Golems
		return len(g) == 1 && g[0].Clay == OfOre && golemsAgainst == [...]int{1, 2, 5} // marching is in TestGolemsOfOreMarch
	},
	"Golem heilen": func() bool {
		w := workshop()
		at := Place{9, 9}
		w.Village.Golems = []Golem{{At: at, From: at, Health: 10}}
		w.Put(Stone, at)
		return w.Village.Golems[0].Health == full
	},
	"Hütte": func() bool {
		w := workshop()
		at := w.Village.Home.plus(Place{2, 0})
		w.Village.Wish = &Wish{HutWish, 0, at, 1 << 30}
		before := w.curiosity()
		w.Put(Stone, at)
		w.Village.NextWish = 1 << 30
		pass(w, 30)
		return w.Huts() == 1 && w.curiosity() > before
	},
	"Matsch": func() bool {
		dry, _ := raider()
		wet, _ := raider()
		for i := range wet.Tiles {
			wet.Tiles[i].Wet = fullWet
		}
		pass(dry, 7)
		pass(wet, 7)
		a, b := dry.Raid.Robots[0], wet.Raid.Robots[0]
		return a.At.X-4 >= 2*(b.At.X-4) && b.Health < full
	},
	"Mauer": func() bool {
		w, m := raider()
		for y := range Height {
			w.At(Place{5, y}).Thing = StoneThing
		}
		pass(w, 4)
		return m.At.X == 4 && m.Health < full && crushTime == 5*TicksPerSecond
	},
	"Beben": func() bool {
		w, m := raider()
		w.Cast(Earth, m.At)
		pass(w, 1)
		return m.At.X == 4 && m.Health == full-quakeHarm && quakeTime == 2*TicksPerSecond
	},
	"Frieden": func() bool {
		w, _ := raider()
		for x := 6; x < 9; x++ {
			w.Put(Ore, Place{x, 6})
		}
		pass(w, 60)
		return w.Raid.Trust == 1 && len(w.Raid.Robots) == 0 && oreSmell == 5 && robotLoad == 3 && peaceTrust == 12
	},
	"Lager angreifen": func() bool {
		w := field(0)
		w.Lairs = []Lair{{Kind: OrcCamp, At: middle, Health: full}, {Kind: Fortress, At: Place{5, 5}, Health: full}}
		for i := range w.Lairs {
			w.At(w.Lairs[i].At).Thing = LairThing
			w.Cast(Fire, w.Lairs[i].At)
		}
		return full-w.Lairs[0].Health == 3*(full-w.Lairs[1].Health) && shakeTime == 3*TicksPerSecond
	},
	"Dein Volk locken": func() bool {
		w, p := camp()
		at := Place{9, 6}
		before := w.Village.Sees(Place{12, 6})
		w.Cast(Water, at)
		w.sign(at, false)
		pass(w, 5)
		return p.At.far(at) <= 1 && !before && w.Village.Sees(Place{12, 6})
	},
	"Volk vertreiben": func() bool {
		w, p := camp()
		at := Place{4, 6}
		w.sign(at, true)
		pass(w, 2)
		return p.At.far(at) > 2
	},
}

func TestTheGuideIsTrue(t *testing.T) {
	titles := map[string]bool{}
	for _, page := range Guide {
		if titles[page.Title] || len(page.Icons) != 3 || page.Text == "" {
			t.Errorf("%q is twice there or lacks something", page.Title)
		}
		titles[page.Title] = true
		proof := proofs[page.Title]
		if page.Combo != (proof != nil) {
			t.Errorf("%q: combination %v, proof %v", page.Title, page.Combo, proof != nil)
		} else if proof != nil && !proof() {
			t.Errorf("%q is not true", page.Title)
		}
	}
	for title := range proofs {
		if !titles[title] {
			t.Errorf("no page for %q", title)
		}
	}
}

func TestPaging(t *testing.T) {
	g := open(&memory{})
	begin(g)
	g.Update(Input{Pause: true}, frame)
	press := func(label string) {
		for _, b := range g.Menu.Buttons {
			if b.Label == label {
				g.Update(Input{Tap: center(b.Area)}, frame)
				return
			}
		}
		t.Fatalf("no %q in %s", label, labels(g))
	}
	press(textGuide)
	if g.Screen != IndexScreen || len(g.Menu.Buttons) != len(Guide)+1 {
		t.Fatalf("screen %d", g.Screen)
	}
	for _, b := range g.Menu.Buttons {
		if b.Area.H < 72 || b.Area.X < 0 || b.Area.X+b.Area.W > ScreenWidth || b.Area.Y+b.Area.H > ScreenHeight {
			t.Errorf("%s at %v", b.Label, b.Area)
		}
	}
	press(Guide[0].Title)
	for _, b := range g.Menu.Buttons {
		if b.Area.H < 72 || b.Area.X+b.Area.W > ScreenWidth {
			t.Errorf("%s at %v", b.Label, b.Area)
		}
	}
	for i := range Guide {
		if g.Page().Title != Guide[i].Title {
			t.Fatalf("page %d is %s", i, g.Page().Title)
		}
		g.Update(Input{Confirm: true}, frame)
	}
	if g.page != 0 {
		t.Error("the last page does not lead to the first")
	}
	g.Update(Input{Force: true}, frame)
	if g.page != len(Guide)-1 {
		t.Error("L1 does not turn back")
	}
	g.Update(Input{Matter: true}, frame)
	press(textIndex)
	press(textClose)
	if g.Screen != PauseScreen {
		t.Errorf("it closes to screen %d", g.Screen)
	}
	g.openTitle()
	press(textGuide)
	g.Update(Input{Back: true}, frame)
	if g.Screen != TitleScreen {
		t.Error("B does not close it")
	}
	g.resume()
	g.Update(Input{Tap: center(GuideArea)}, frame)
	press(Guide[3].Title)
	g.Update(Input{Back: true}, frame)
	g.Update(Input{Back: true}, frame)
	if g.Screen != PlayScreen {
		t.Errorf("it does not go back to the game but to %d", g.Screen)
	}
}

// pupil follows the hints like somebody who only reads the panel.
func TestLessons(t *testing.T) {
	for seed := range uint64(30) {
		m := &memory{}
		g := NewGame(Options{Store: m, Seed: func() uint64 { return seed }})
		g.Update(Input{Confirm: true}, frame)
		g.Update(Input{Confirm: true}, frame) // with the lessons
		p := g.Play
		if p.lesson != 1 {
			t.Fatal("no lesson")
		}
		seen := 0
		for s := 0; p.lesson > 0 && s < 1500; s++ {
			if p.lesson != seen {
				seen = p.lesson
				g.Save()
				if again, err := decode(m.data); err != nil || again.lesson != seen {
					t.Fatal("the lesson is forgotten")
				}
			}
			w, home := p.World, p.World.Village.Home
			at, use := p.Cursor, s%4 == 0
			switch p.lesson {
			case 1:
				p.Cursor, use = p.Cursor.plus(Place{1, 0}), false
			case 5:
				if use = use && w.Village.Wish != nil; use {
					at = w.Village.Wish.At
				}
			case 6:
				if near, ok := w.plot(1, 2); ok {
					at = near
				}
				use = s%40 == 0
			case 7:
				at = home
				for w.Village.Sees(at.plus(Place{-1, 0})) {
					at.X--
				}
			case 8:
				g.openGuide()
				g.resume()
				use = false
			default:
				at = w.garden()
			}
			in := Input{}
			if hint, ok := p.Hint(); use && ok {
				p.Cursor = at
				in.Tap = center(hint)
			} else if use {
				p.Cursor = at
				in.Force = true
			}
			g.Update(in, 250_000_000)
			if len(w.Raid.Robots) > 0 && p.lesson > 0 {
				t.Fatal("machines come during the lessons")
			}
		}
		if p.lesson != 0 {
			t.Errorf("seed %d: stuck in lesson %d with %+v", seed, p.lesson, p.World.Village.People)
		}
		if left := p.World.Raid.Lands - p.World.Tick; left < 170*TicksPerSecond {
			t.Errorf("only %d ticks until the first attack", left)
		}
	}
}
