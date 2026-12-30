package core

import (
	"flag"
	"slices"
	"testing"
)

var balance = flag.Bool("balance", false, "print how villages fare with and without help")

// help is a simple god: rain near the camp and seeds around it, now and then.
func help(w *World, second int) {
	home := w.Village.Home
	at := func(salt int) Place {
		return Place{min(max(home.X+int(w.chance(home, salt)*7)-3, 0), Width-1), min(max(home.Y+int(w.chance(home, salt+1)*7)-3, 0), Height-1)}
	}
	if second%6 == 0 {
		p := at(200)
		w.Cast(Water, p)
		w.sign(p, false)
	}
	if second%10 == 0 {
		p := at(210)
		w.Put(Seed, p)
		w.sign(p, false)
	}
}

// fare returns how many people live on average after each of the minutes.
func fare(helped bool, seeds int, minutes ...int) []float64 {
	sum := make([]float64, len(minutes))
	for seed := range uint64(seeds) {
		w := NewWorld(seed)
		for s := range slices.Max(minutes) * 60 {
			if helped {
				help(w, s)
			}
			pass(w, 1)
			if i := slices.Index(minutes, (s+1)/60); i >= 0 && (s+1)%60 == 0 {
				sum[i] += float64(len(w.Village.People)) / float64(seeds)
			}
		}
	}
	return sum
}

func TestHelpMatters(t *testing.T) {
	seeds := 20
	if *balance {
		seeds = 100
	}
	alone, helped := fare(false, seeds, 2, 5, 10, 20), fare(true, seeds, 2, 5, 10, 20)
	t.Logf("people after 2, 5, 10, 20 minutes: alone %.1f, helped %.1f", alone, helped)
	if alone[0] < settlers-1 {
		t.Error("they die before the player can do anything")
	}
	if helped[2] < alone[2]+2 || helped[2] < settlers {
		t.Error("the god makes no difference")
	}
}

// camp is a field with one person at the camp, far from everything.
func camp() (*World, *Person) {
	w := field(40)
	w.Village = Village{Home: Place{3, 6}}
	p := w.born(childTime)
	p.Thirst, p.Hunger = 0, 0
	return w, p
}

func TestNobodyKnowsWhatNobodySaw(t *testing.T) {
	w, p := camp()
	w.At(Place{12, 6}).Thing = SpringThing
	w.see(p.At)
	if w.Village.remembers(Place{12, 6}, water) {
		t.Fatal("the spring is known from far away")
	}
	p.Thirst = need
	pass(w, 60)
	if p.Thirst >= need || !w.Village.remembers(Place{12, 6}, water) {
		t.Errorf("after a minute thirst is %d", p.Thirst)
	}
}

func TestRainIsDrunkAndFruitIsEaten(t *testing.T) {
	w, p := camp()
	p.Thirst = need
	w.At(p.At).Wet = 60
	w.Cast(Water, p.At)
	pass(w, 10)
	if p.Thirst > 25 {
		t.Errorf("thirst %d although it rained", p.Thirst)
	}
	tree := w.At(Place{5, 6})
	tree.Plant, tree.Fruit = Tree, 1
	p.Hunger = need
	pass(w, 10)
	if p.Hunger > 10 || tree.Fruit != 0 {
		t.Errorf("hunger %d, fruit %d", p.Hunger, tree.Fruit)
	}
}

func TestSignsLeadThem(t *testing.T) {
	w, p := camp()
	at := Place{9, 6}
	w.sign(at, false)
	pass(w, 4)
	if p.At.far(at) > 1 {
		t.Errorf("curious, but at %v", p.At)
	}
	p.Goal, p.Thirst = Rest, urgent
	before := p.Goal
	w.sign(Place{4, 6}, false)
	if p.Goal != before {
		t.Error("a sign counts more than great thirst")
	}
	w, p = camp()
	w.sign(Place{4, 6}, true)
	pass(w, 2)
	if p.At.far(Place{4, 6}) < 3 {
		t.Errorf("stays at %v beside the fire", p.At)
	}
}

func TestStonesBlockTheWay(t *testing.T) {
	w, _ := camp()
	for y := range Height {
		w.At(Place{6, y}).Thing = StoneThing
	}
	if _, _, found := w.route(Place{3, 6}, 0, func(q Place) bool { return q.X > 6 }); found {
		t.Error("somebody walks through a wall")
	}
}

func TestEverybodyCanReachWater(t *testing.T) {
	for seed := range uint64(300) {
		w := NewWorld(seed)
		_, steps, found := w.route(w.Village.Home, 0, func(q Place) bool { return w.At(q).Thing == SpringThing })
		if !found || steps < 4 || steps > 12 {
			t.Errorf("seed %d: spring in %d steps, %v", seed, steps, found)
		}
	}
}

// The numbers of people stay in their bounds whatever the hands do.
func TestPeopleInTrouble(t *testing.T) {
	for seed := range uint64(30) {
		w := NewWorld(seed)
		for s := range 300 {
			p := Place{int(w.chance(middle, 1) * Width), int(w.chance(middle, 2) * Height)}
			w.Cast(Force(s%int(forces)), p)
			w.sign(p, s%int(forces) == int(Fire))
			w.Put(Matter(s/3%int(matters)), p)
			pass(w, 1)
			if !w.Village.valid() || w.Village.Store < 0 || w.Village.Store > storeMost {
				t.Fatalf("seed %d: %+v", seed, w.Village)
			}
			for _, q := range w.Village.People {
				if tile := w.At(q.At); tile.Fruit < 0 || tile.Wet < 0 || tile.Ground == Sea {
					t.Fatalf("seed %d: %+v on %+v", seed, q, *tile)
				}
			}
		}
	}
}
