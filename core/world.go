package core

import "slices"

// Width and Height are the size of the map in tiles.
const (
	Width  = 60
	Height = 36
)

type (
	Ground uint8
	Plant  uint8
	Thing  uint8 // lies on the ground, nothing grows or burns there
	Wind   uint8
)

const (
	Sea Ground = iota
	Sand
	Meadow
	Rock
)

const (
	NoPlant Plant = iota
	SeedPlant
	Sprout
	Tree
)

const (
	NoThing Thing = iota
	StoneThing
	OreThing
	SpringThing // fresh water, it never runs dry
	SiteThing   // here the people build
	HutThing
	StatueThing
	RuinThing
	LairThing
)

const (
	Calm Wind = iota
	East
	South
	West
	North
)

// Tile is one square of the map.
type Tile struct {
	Ground Ground `json:"g"`
	Plant  Plant  `json:"p,omitempty"`
	Thing  Thing  `json:"t,omitempty"`
	Wet    int    `json:"w,omitempty"` // 0 to fullWet
	Age    int    `json:"a,omitempty"` // ticks since the plant last changed
	Fire   int    `json:"f,omitempty"` // ticks it still burns
	Fruit  int    `json:"r,omitempty"` // on a tree
}

// Damp reports whether a plant grows here.
func (t Tile) Damp() bool { return t.Wet >= growWet }

// Puddle reports whether so much water stands here that people can drink it.
func (t Tile) Puddle() bool { return t.Ground != Sea && t.Wet >= puddleWet }

// Place is a square on the map.
type Place struct{ X, Y int }

// far is the number of steps between two places without obstacles.
func (p Place) far(q Place) int { return max(p.X-q.X, q.X-p.X) + max(p.Y-q.Y, q.Y-p.Y) }

// within reports whether q lies in a circle around p.
func (p Place) within(q Place, radius int) bool {
	dx, dy := p.X-q.X, p.Y-q.Y
	return dx*dx+dy*dy <= radius*radius+radius
}

func (p Place) inside() bool { return p.X >= 0 && p.X < Width && p.Y >= 0 && p.Y < Height }

func (p Place) plus(d Place) Place { return Place{p.X + d.X, p.Y + d.Y} }

// around are the four neighbors in the order of the winds that blow there.
var around = [4]Place{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

// World is the map and all that happens there without the player.
type World struct {
	Seed     uint64               `json:"seed"`
	Tick     int                  `json:"tick"`
	Wind     Wind                 `json:"wind"`
	WindLeft int                  `json:"windLeft"`
	Tiles    [Height * Width]Tile `json:"tiles"`
	Village  Village              `json:"village"`
	Raid     Raid                 `json:"raid"`

	Cloud     *Cloud      `json:"cloud,omitempty"`
	NextCloud int         `json:"nextCloud,omitempty"`
	Bolt      Bolt        `json:"bolt"`
	Lairs     []Lair      `json:"lairs,omitempty"`
	Finds     []Find      `json:"finds,omitempty"`
	Rested    [forces]int `json:"rested"`           // the tick from which each force is ready
	Fallen    bool        `json:"fallen,omitempty"` // the fortress of the machines

	Outcome Outcome `json:"outcome,omitempty"`

	news  []string // what happened, until somebody reads it
	marks []Mark   // the same for the picture
}

// NewWorld makes an island. The same seed always gives the same one.
func NewWorld(seed uint64) *World {
	w := &World{Seed: seed}
	w.raise()
	middle := w.At(Place{Width / 2, Height / 2}) // here the player starts
	*middle = Tile{Ground: Meadow, Wet: burnWet}
	w.settle()
	w.connect()
	w.populate()
	w.Raid.Lands = firstRaid
	w.NextCloud, w.Village.NextWish = firstCloud, firstWish
	return w
}

// raise makes the land.
func (w *World) raise() {
	var heights [Height * Width]float64
	for i := range heights { // high in the middle and low at the edge, with hills from the noise
		x, y := i%Width, i/Width
		dx, dy := float64(2*x+1)/Width-1, float64(2*y+1)/Height-1
		heights[i] = (w.noise(x, y, 4)-0.5)*0.9 + (w.noise(x, y, 11)-0.5)*0.9 - (dx*dx+dy*dy)*0.85
	}
	// Every island has the same share of each ground, only the shape differs.
	sorted := heights
	slices.Sort(sorted[:])
	level := func(share float64) float64 { return sorted[int(share*float64(len(sorted)))] }
	sea, sand, rock := level(0.30), level(0.44), level(0.92)
	for y := range Height {
		for x := range Width {
			p := Place{x, y}
			t := w.At(p)
			switch height := heights[y*Width+x]; {
			case height < sea:
				t.Ground = Sea
			case height < sand:
				t.Ground = Sand
			case height < rock:
				t.Ground = Meadow
			default:
				t.Ground = Rock
			}
			if t.Ground == Meadow {
				t.Wet = 15 + int(w.chance(p, 1)*40)
				if w.chance(p, 2) < 0.12 {
					t.Plant, t.Wet, t.Fruit = Tree, 55, 1
				}
			}
			if t.Ground == Rock && w.chance(p, 3) < 0.25 {
				t.Thing = OreThing
			}
		}
	}
}

// At returns the tile at p, which must lie on the map.
func (w *World) At(p Place) *Tile { return &w.Tiles[p.Y*Width+p.X] }

// chance is a number from 0 to 1 that depends only on the seed, the tick, the place and
// what it is for. So a saved world goes on exactly as it would have.
func (w *World) chance(p Place, salt int) float64 {
	h := w.Seed
	for _, v := range [...]int{w.Tick, p.X, p.Y, salt} {
		h += uint64(v) + 0x9e3779b97f4a7c15 // splitmix64
		h = (h ^ h>>30) * 0xbf58476d1ce4e5b9
		h = (h ^ h>>27) * 0x94d049bb133111eb
		h ^= h >> 31
	}
	return float64(h>>11) / (1 << 53)
}

// noise is smooth from tile to tile: values on a grid of cells, blended between.
func (w *World) noise(x, y, cell int) float64 {
	corner := func(i, j int) float64 { return w.chance(Place{x/cell + i, y/cell + j}, 1000*(cell-4)) }
	fx, fy := float64(x%cell)/float64(cell), float64(y%cell)/float64(cell)
	top := corner(0, 0)*(1-fx) + corner(1, 0)*fx
	low := corner(0, 1)*(1-fx) + corner(1, 1)*fx
	return top*(1-fy) + low*fy
}

// Step lets a tenth of a second pass.
func (w *World) Step() {
	w.Tick++
	if w.WindLeft > 0 {
		if w.WindLeft--; w.WindLeft == 0 {
			w.Wind = Calm
		}
	}
	before := w.Tiles // so that nothing runs over the whole map within one tick
	for y := range Height {
		for x := range Width {
			p := Place{x, y}
			w.dry(p)
			w.burn(p, &before)
			w.grow(p, &before)
		}
	}
	w.weather()
	w.pray()
	w.live()
	w.stand()
	w.attack()
	w.lurk()
}

func (w *World) dry(p Place) {
	t := w.At(p)
	if t.Ground == Sea || (w.Tick+p.X+p.Y)%dryEvery != 0 {
		return
	}
	least := 0
	for _, d := range around {
		if n := p.plus(d); n.inside() && (w.At(n).Ground == Sea || w.At(n).Thing == SpringThing) {
			least = shoreWet
		}
	}
	if t.Wet > least {
		t.Wet--
	} else if t.Wet < least {
		t.Wet++
	}
}

// burn lets a fire go on and jump over. Wind drives it one way, without wind it is slow.
func (w *World) burn(p Place, before *[Height * Width]Tile) {
	if before[p.Y*Width+p.X].Fire == 0 {
		return
	}
	t := w.At(p)
	if t.Fire == 0 {
		return
	}
	t.Fire--
	t.Wet = max(t.Wet-1, 0)
	if t.Fire == 0 {
		t.Plant, t.Age, t.Fruit = NoPlant, 0, 0
	}
	for i, d := range around {
		odds := 0.012
		if w.Wind != Calm {
			odds = 0.002
			if int(w.Wind)-1 == i {
				odds = 0.08
			}
		}
		if n := p.plus(d); n.inside() && w.chance(p, 10+i) < odds {
			w.At(n).ignite()
		}
	}
}

func (t *Tile) ignite() bool {
	if t.Plant < Sprout || t.Wet > burnWet || t.Fire > 0 {
		return false
	}
	t.Fire = burnTime
	return true
}

func (w *World) grow(p Place, before *[Height * Width]Tile) {
	t := w.At(p)
	if before[p.Y*Width+p.X].Plant == NoPlant || t.Plant == NoPlant || t.Fire > 0 || !t.Damp() {
		return
	}
	t.Age++
	if t.Plant == Tree && t.Fruit < mostFruit && (w.Tick+p.X*37+p.Y*91)%fruitEvery == 0 {
		t.Fruit++
	}
	switch {
	case t.Plant < Tree && t.Age >= growTime:
		t.Plant++
		t.Age = 0
	case t.Plant == Tree && t.Age >= seedEvery: // a tree sows, the wind says where
		t.Age = 0
		way := int(w.chance(p, 20) * 4)
		if w.Wind != Calm {
			way = int(w.Wind) - 1
		}
		if n := p.plus(around[way]); n.inside() {
			w.At(n).sow()
		}
	}
}

func (t *Tile) sow() bool {
	if t.Ground != Meadow || t.Plant != NoPlant || t.Thing != NoThing {
		return false
	}
	t.Plant, t.Age = SeedPlant, 0
	return true
}

// Count returns how many trees stand and how many tiles burn.
func (w *World) Count() (trees, fires int) {
	for _, t := range w.Tiles {
		if t.Plant == Tree {
			trees++
		}
		if t.Fire > 0 {
			fires++
		}
	}
	return trees, fires
}
