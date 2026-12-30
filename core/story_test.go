package core

import "testing"

// Whole stories with gods that play one way to the end, at one deed a second.
var stories = []struct {
	name string
	want Outcome
	act  func(w *World, second int)
}{
	{"idle", Lost, func(*World, int) {}},
	{"war", War, func(w *World, s int) {
		if r := w.Raid.Robots; len(r) > 0 {
			if s%2 == 0 {
				at := r[s%len(r)].At
				w.Cast(Water, at)
				w.sign(at, false)
			}
			return
		}
		help(w, s)
		if s%10 == 5 && w.Village.room() {
			w.Put(Stone, w.Village.Home.plus(around[s/10%4]))
		}
	}},
	{"peace", Peace, func(w *World, s int) { // ore where the ship lands, and for whoever walks on
		r := &w.Raid
		if _, coming := r.Coming(w.Tick); coming {
			beach := w.beach(*r.Ship)
			for i := range w.Tiles {
				p := Place{i % Width, i / Width}
				if p.far(beach) <= 3 && p.far(w.Village.Home) > 4 && w.At(p).Ground != Sea && w.At(p).Thing == NoThing && w.At(p).Plant == NoPlant {
					w.Put(Ore, p)
					return
				}
			}
		}
		if len(r.Robots) > 0 {
			if m := r.Robots[s%len(r.Robots)]; m.Ore < robotLoad {
				w.Put(Ore, m.At)
			}
			return
		}
		help(w, s)
	}},
}

func TestStories(t *testing.T) {
	seeds := uint64(12)
	if *balance {
		seeds = 60
	}
	for _, story := range stories {
		count, minutes, ended := [Lost + 1]int{}, 0, 0
		for seed := range seeds {
			w := NewWorld(seed)
			for s := 0; w.Outcome == Open && s < 60*60; s++ {
				story.act(w, s)
				pass(w, 1)
			}
			count[w.Outcome]++
			if w.Outcome != Open {
				minutes += w.Tick / TicksPerSecond / 60
				ended++
			}
		}
		t.Logf("%-5s: open %d, war %d, peace %d, lost %d, after %d minutes", story.name, count[Open], count[War], count[Peace], count[Lost], minutes/max(ended, 1))
		if count[story.want]*2 < int(seeds) {
			t.Errorf("%s does not lead to its end", story.name)
		}
	}
}
