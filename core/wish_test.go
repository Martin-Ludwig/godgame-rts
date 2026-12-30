package core

import "testing"

// answer grants every wish a few seconds after it was spoken.
func answer(w *World, second int) {
	if v := w.Village.Wish; v != nil && second%5 == 0 {
		switch v.Kind {
		case RainWish:
			w.Cast(Water, v.At)
		case SeedWish:
			w.Put(Seed, v.At)
		case HutWish:
			w.Put(Stone, v.At)
		case GolemWish:
			w.Put(Ore, v.At)
		}
	}
}

// Something has to happen all the time, above all in the first minutes.
func TestSomethingHappens(t *testing.T) {
	const seeds, minutes = 40, 4
	for _, god := range []func(*World, int){func(*World, int) {}, answer} {
		news, granted, huts, statues := 0.0, 0.0, 0.0, 0
		for seed := range uint64(seeds) {
			w := NewWorld(seed)
			for s := range minutes * 60 {
				god(w, s)
				for range TicksPerSecond {
					w.Step()
					if w.takeNews() != "" {
						news++
					}
				}
			}
			granted += float64(w.Village.Faith) / seeds
			huts += float64(w.Huts()) / seeds
			if w.has(StatueThing) {
				statues++
			}
		}
		t.Logf("news in a minute %.1f, granted %.1f, huts %.1f, statues %d of %d", news/seeds/minutes, granted, huts, statues, seeds)
		if news/seeds/minutes < 3 {
			t.Error("too little happens")
		}
	}
}

func TestAWishIsGranted(t *testing.T) {
	w, p := camp()
	at := Place{5, 6}
	w.see(p.At)
	w.Village.Wish = &Wish{HutWish, p.ID, at, 1 << 20}
	pass(w, 3)
	if p.Goal != Pray || p.At.far(at) != 1 {
		t.Fatalf("%v at %v", p.Goal, p.At)
	}
	if s := w.Put(Stone, Place{8, 6}); s == sayThanks {
		t.Error("the wrong place is right too")
	}
	if s := w.Put(Stone, at); s != sayThanks || w.Village.Faith != 1 || w.At(at).Thing != SiteThing {
		t.Fatal(s, w.Village.Faith, *w.At(at))
	}
	p.Thirst, p.Hunger, w.Village.NextWish = 0, 0, 1<<20
	pass(w, 25)
	if w.Huts() != 1 {
		t.Errorf("no hut: %+v", w.Village.Site)
	}
	w.trample(at)
	if w.Huts() != 0 {
		t.Error("machines walk through huts")
	}
}

func TestCloudsFollowTheWind(t *testing.T) {
	w := field(0)
	w.Cloud = &Cloud{X: 5 * cloudSteps, Y: 6 * cloudSteps, Drift: East}
	pass(w, 5)
	if w.At(Place{7, 6}).Wet < 20 || w.At(Place{7, 1}).Wet != 0 {
		t.Error("no rain below the cloud")
	}
	w.Wind, w.WindLeft = South, 1000
	x := w.Cloud.X
	pass(w, 3)
	if w.Cloud.X != x || w.Cloud.Y <= 6*cloudSteps {
		t.Errorf("%+v does not follow the wind", *w.Cloud)
	}
	pass(w, 60)
	if w.Cloud != nil && w.Cloud.Y > 6*cloudSteps {
		t.Error("it stays for ever")
	}
}
