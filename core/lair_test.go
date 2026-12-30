package core

import (
	"os"
	"testing"
	"time"
)

// The village of 0.6 goes on where it was, in the middle of a larger world.
func TestIslandBecomesPartOfTheWorld(t *testing.T) {
	data, err := os.ReadFile("testdata/save_0.6.0.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := decode(data)
	if err != nil {
		t.Fatal(err)
	}
	w := p.World
	if len(w.Village.People) != 6 || w.Village.Faith != 19 || w.Huts() != 4 || !w.has(StatueThing) {
		t.Errorf("%d people, %d granted, %d huts", len(w.Village.People), w.Village.Faith, w.Huts())
	}
	for _, q := range w.Village.People {
		if w.At(q.At).Ground == Sea {
			t.Errorf("%s stands in the sea", q.name())
		}
	}
	if len(w.Lairs) < 5 || w.fortress() == nil {
		t.Errorf("only %d lairs", len(w.Lairs))
	}
	pass(w, 60)
	if len(w.Village.People) < 5 {
		t.Error("they do not survive the change")
	}
}

func TestEverythingCanBeReached(t *testing.T) {
	finds, lairs := 0, 0
	for seed := range uint64(100) {
		w := NewWorld(seed)
		walk := w.reach(w.Village.Home)
		if w.fortress() == nil {
			t.Errorf("seed %d has no fortress", seed)
		}
		for _, l := range w.Lairs {
			lairs++
			near := false
			for _, d := range around {
				if n := l.At.plus(d); n.inside() && walk[n.Y*Width+n.X] > 0 {
					near = true
				}
			}
			if !near || l.At.far(w.Village.Home) < 8 || l.Found {
				t.Errorf("seed %d: %v at %v, camp at %v", seed, l.Kind, l.At, w.Village.Home)
			}
		}
		for _, f := range w.Finds {
			finds++
			if walk[f.At.Y*Width+f.At.X] == 0 {
				t.Errorf("seed %d: %v cannot be reached", seed, f)
			}
		}
	}
	t.Logf("%.1f lairs, %.1f things to find", float64(lairs)/100, float64(finds)/100)
	if lairs < 550 || finds < 800 {
		t.Error("the world is too empty")
	}
}

// With a god who grants wishes the people see more and more of the world.
func TestTheyExplore(t *testing.T) {
	seeds := 5
	if *balance {
		seeds = 40
	}
	for name, god := range map[string]func(*World, int){"alone ": func(*World, int) {}, "helped": answer} {
		var seen, found, met, people [4]float64
		for seed := range uint64(seeds) {
			w := NewWorld(seed)
			for s := range 20 * 60 {
				if w.Outcome != Open {
					break
				}
				god(w, s)
				pass(w, 1)
				for i, minute := range [...]int{1, 5, 10, 20} {
					if s+1 != minute*60 {
						continue
					}
					for _, m := range w.Village.Mind {
						if m != 0 {
							seen[i] += 100.0 / Width / Height / float64(seeds)
						}
					}
					found[i] += float64(10-len(w.Finds)) / float64(seeds)
					people[i] += float64(len(w.Village.People)) / float64(seeds)
					for _, l := range w.Lairs {
						if l.Found {
							met[i] += 1.0 / float64(seeds)
						}
					}
				}
			}
		}
		t.Logf("%s after 1, 5, 10, 20 minutes: %.0f %% seen, %.1f found, %.1f lairs, %.1f people", name, seen, found, met, people)
		if name == "helped" && (seen[1] < 25 || seen[1] > 80 || seen[2] < seen[1]) {
			t.Error("they explore too much or too little")
		}
	}
}

func TestLairs(t *testing.T) {
	w, p := camp()
	at := Place{20, 6}
	w.At(at).Thing = LairThing
	w.Lairs = []Lair{{Kind: WolfDen, At: at, Health: full}}
	w.whelp(&w.Lairs[0])
	p.At, p.From = Place{18, 6}, Place{18, 6}
	pass(w, 6)
	if p.Health == full {
		t.Error("the wolf does nothing")
	}
	if !w.Lairs[0].Found {
		t.Error("nobody has seen the den")
	}
	before := w.Lairs[0].Health
	w.Cast(Fire, at)
	w.Cast(Fire, at)
	if h := w.Lairs[0].Health; h != before-shakeFire {
		t.Errorf("fire leaves %d", h)
	}
	w.Lairs[0].Health = 0
	pass(w, 1)
	if len(w.Lairs) != 0 || w.At(at).Thing != RuinThing || w.Village.Store == 0 {
		t.Error("it does not fall")
	}
}

func TestGolemsOfOreMarch(t *testing.T) {
	w, _ := camp()
	at := Place{22, 6}
	w.At(at).Thing = LairThing
	w.Lairs = []Lair{{Kind: OrcCamp, At: at, Health: full, Found: true}}
	for range 4 {
		w.whelp(&w.Lairs[0])
	}
	for i := range 3 {
		w.Village.Golems = append(w.Village.Golems, Golem{ID: i, Clay: OfOre, At: Place{4, 5 + i}, From: Place{4, 5 + i}, Health: full})
	}
	pass(w, 60)
	if len(w.Lairs) != 0 {
		t.Errorf("the camp stands: %+v, golems %+v", w.Lairs[0], w.Village.Golems)
	}
}

func TestMistAndMap(t *testing.T) {
	g := open(&memory{})
	begin(g)
	p := g.Play
	view := p.View
	from, to := Point{300, 200}, Point{200, 150}
	g.Update(Input{Tap: &from, Touch: &from}, frame)
	g.Update(Input{Touch: &to}, frame)
	g.Update(Input{}, frame)
	if p.View != (Point{view.X + 100, view.Y + 50}) {
		t.Errorf("a push moves from %v to %v", view, p.View)
	}
	p.Cursor = Place{0, 0}
	deeds := p.Deed.No
	g.Update(Input{Force: true}, frame)
	if p.Deed.No != deeds || p.Message != sayMist {
		t.Error("the god acts where nobody sees it")
	}
	p.center(p.Cursor)
	signs := p.Signs()
	if len(signs) == 0 || signs[len(signs)-1].Kind != HomeSign {
		t.Fatalf("%+v", signs)
	}
	g.Update(Input{Tap: &signs[len(signs)-1].On}, frame)
	if p.Cursor != p.World.Village.Home {
		t.Errorf("the sign leads to %v", p.Cursor)
	}
	g.Update(Input{Atlas: true}, frame)
	if g.Screen != AtlasScreen {
		t.Fatal("no map")
	}
	g.Update(Input{Tap: &Point{AtlasArea.X + 15, AtlasArea.Y + 25}}, frame)
	if g.Screen != PlayScreen || p.Cursor != (Place{1, 2}) {
		t.Errorf("screen %d, hand at %v", g.Screen, p.Cursor)
	}
}

func BenchmarkStep(b *testing.B) {
	w := NewWorld(3)
	for s := range 600 {
		answer(w, s)
		pass(w, 1)
	}
	w.Raid.Lands = 0
	b.ResetTimer()
	start := time.Now()
	for range b.N {
		w.Step()
	}
	took, slowest := time.Since(start), time.Duration(0)
	for range 6000 {
		start := time.Now()
		w.Step()
		slowest = max(slowest, time.Since(start))
	}
	b.ReportMetric(float64(slowest.Microseconds()), "us/slowest")
	b.ReportMetric(float64(took.Microseconds())/float64(b.N), "us/tick")
}
