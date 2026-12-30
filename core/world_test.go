package core

import (
	"reflect"
	"testing"
)

// field is a world of meadow with the given moisture, without sea and hills.
func field(wet int) *World {
	w := &World{Seed: 5, Raid: Raid{Lands: 1 << 30}}
	for i := range w.Tiles {
		w.Tiles[i] = Tile{Ground: Meadow, Wet: wet}
	}
	return w
}

func pass(w *World, seconds int) {
	for range seconds * TicksPerSecond {
		w.Step()
	}
}

var middle = Place{Width / 2, Height / 2}

func TestIslands(t *testing.T) {
	for seed := range uint64(200) {
		w := NewWorld(seed)
		if !reflect.DeepEqual(w, NewWorld(seed)) {
			t.Fatalf("seed %d gives two worlds", seed)
		}
		var count [Rock + 1]int
		for _, tile := range w.Tiles {
			count[tile.Ground]++
		}
		if count[Sea] < 20 || count[Meadow] < 40 || count[Rock] < 3 {
			t.Errorf("seed %d: sea, sand, meadow, rock %v", seed, count)
		}
	}
}

func TestSeedNeedsTimeAndWater(t *testing.T) {
	dry := field(0)
	dry.Put(Seed, middle)
	pass(dry, 60)
	if p := dry.At(middle).Plant; p != SeedPlant {
		t.Errorf("without water it becomes %v", p)
	}
	w := field(0)
	w.Put(Seed, middle)
	w.Cast(Water, middle)
	w.Cast(Water, middle)
	pass(w, 5)
	if p := w.At(middle).Plant; p != SeedPlant {
		t.Errorf("after five seconds it is already %v", p)
	}
	pass(w, 25)
	if p := w.At(middle).Plant; p != Tree {
		t.Errorf("after half a minute it is %v with moisture %d", p, w.At(middle).Wet)
	}
}

func TestFire(t *testing.T) {
	w := field(0)
	for i := range w.Tiles {
		w.Tiles[i].Plant = Tree
	}
	if s := w.Cast(Fire, middle); s != sayFire {
		t.Fatal(s)
	}
	w.Cast(Water, middle)
	if _, fires := w.Count(); fires != 0 {
		t.Error("rain does not put it out")
	}
	w.At(middle).Wet = fullWet
	w.At(middle).Plant = Tree
	if s := w.Cast(Fire, middle); s != sayFire { // the heat dries it down to 55
		t.Error(s)
	}
	w.At(middle).Fire = 0
	w.At(middle).Wet = fullWet
	if w.At(middle).ignite() {
		t.Error("a soaked tree burns")
	}
}

func TestWindDrivesFire(t *testing.T) {
	east, west := 0, 0
	for seed := range uint64(40) {
		w := field(0)
		w.Seed = seed
		for i := range w.Tiles {
			w.Tiles[i].Plant = Tree
		}
		w.Cast(Air, middle)
		w.Cast(Fire, middle)
		pass(w, 10)
		for y := range Height {
			for x := range Width {
				if tile := w.At(Place{x, y}); tile.Plant != Tree || tile.Fire > 0 {
					if x > middle.X {
						east++
					} else if x < middle.X {
						west++
					}
				}
			}
		}
	}
	if east < 5*west {
		t.Errorf("wind to the east burned %d tiles there and %d in the west", east, west)
	}
	w := field(0)
	w.Cast(Air, middle)
	pass(w, 20)
	if w.Wind != Calm {
		t.Error("the wind never ends")
	}
}

func TestStoneStopsFire(t *testing.T) {
	w := field(0)
	w.Put(Stone, middle)
	if s := w.Put(Seed, middle); s != sayTaken {
		t.Error(s)
	}
	if w.At(middle).ignite() {
		t.Error("a stone burns")
	}
}

// Whatever the hands do, the map stays valid and every deed gets an answer.
func TestEveryDeedOnEveryTile(t *testing.T) {
	w := NewWorld(9)
	for round := range 6 {
		for y := range Height {
			for x := range Width {
				p := Place{x, y}
				for f := range forces {
					if w.Cast(f, p) == "" {
						t.Fatalf("no answer to %v", f)
					}
				}
				if m := Matter((round + x + y) % int(matters)); w.Put(m, p) == "" {
					t.Fatalf("no answer to %v", m)
				}
				if tile := w.At(p); tile.Ground > Rock || tile.Wet < 0 || tile.Wet > fullWet || tile.Ground == Rock && tile.Plant != NoPlant {
					t.Fatalf("%v is %+v", p, *tile)
				}
			}
		}
		pass(w, 5)
	}
}
