package core

import "strconv"

// The sky does something by itself: clouds cross the island and bring rain, some of them
// lightning. They go where the wind blows, so the god can lead them to a dry forest or
// over the machines.

// Cloud is above the map. X and Y count in cloudSteps for a tile.
type Cloud struct {
	X     int  `json:"x"`
	Y     int  `json:"y"`
	Drift Wind `json:"drift"` // where it goes without wind
	Storm bool `json:"storm,omitempty"`
}

const (
	cloudSteps = 16
	cloudFar   = 14 // tiles from the camp at which clouds come and go
)

func abs(a int) int { return max(a, -a) }

// Over is the middle of the cloud in tiles.
func (c Cloud) Over() (x, y float32) { return float32(c.X) / cloudSteps, float32(c.Y) / cloudSteps }

// At is the tile below its middle. It may lie outside of the map.
func (c Cloud) At() Place {
	return Place{(c.X + cloudSteps/2) / cloudSteps, (c.Y + cloudSteps/2) / cloudSteps}
}

// Way is the step from tile to tile along the wind, none while it is calm.
func (w Wind) Way() Place {
	if w == Calm {
		return Place{}
	}
	return around[w-1]
}

// WindPart is how much of the wind is left, from 1 to 0.
func (w *World) WindPart() float32 { return min(float32(w.WindLeft)/windTime, 1) }

// Bolt is the last lightning.
type Bolt struct {
	At   Place `json:"at"`
	Tick int   `json:"tick"` // 0 if there was none
}

// weather lets a tick pass in the sky.
func (w *World) weather() {
	c := w.Cloud
	if c == nil {
		if w.Tick >= w.NextCloud {
			w.gather()
		}
		return
	}
	way := c.Drift
	if w.Wind != Calm {
		way = w.Wind
	}
	d := around[way-1]
	if w.Wind != Calm { // it chases them
		d = Place{d.X * windPush, d.Y * windPush}
	}
	c.X, c.Y = c.X+d.X, c.Y+d.Y
	home := w.Village.Home
	if at := c.At(); max(abs(at.X-home.X), abs(at.Y-home.Y)) > cloudFar+1 { // it dissolves
		w.Cloud = nil
		w.NextCloud = w.Tick + cloudPause + int(w.chance(middleOfMap, 500)*cloudPause)
		return
	}
	below := c.At()
	for y := below.Y - 2; y <= below.Y+2; y++ {
		for x := below.X - 2; x <= below.X+2; x++ {
			p := Place{x, y}
			if !p.inside() || p.far(below) > 2 {
				continue
			}
			t := w.At(p)
			if t.Ground != Sea && t.Wet < cloudWet {
				t.Wet = min(t.Wet+2, cloudWet)
			}
			if t.Fire > 0 && !c.Storm {
				t.Fire = 0
			}
		}
	}
	if c.Storm && w.Tick%boltEvery == 0 {
		at := below.plus(Place{int(w.chance(below, 510)*7) - 3, int(w.chance(below, 511)*7) - 3})
		if at.inside() {
			w.strike(at)
		}
	}
}

var middleOfMap = Place{Width / 2, Height / 2}

func (w *World) gather() {
	home := w.Village.Home
	c := &Cloud{Drift: East, X: (home.X - cloudFar) * cloudSteps, Y: (home.Y - 5 + int(w.chance(middleOfMap, 501)*11)) * cloudSteps}
	if w.chance(middleOfMap, 502) < 0.5 {
		c.Drift, c.X = West, (home.X+cloudFar)*cloudSteps
	}
	c.Storm = w.Tick > calmStart && w.chance(middleOfMap, 503) < stormShare
	w.Cloud = c
	if c.Storm {
		w.news = append(w.news, newsStorm)
	} else {
		w.news = append(w.news, newsCloud)
	}
}

// strike lets lightning hit a tile and what is beside it.
func (w *World) strike(at Place) {
	w.Bolt = Bolt{at, w.Tick}
	t := w.At(at)
	if t.Plant >= Sprout {
		t.Wet = min(t.Wet, burnWet)
		if t.ignite() {
			w.news = append(w.news, newsBolt)
		}
	}
	w.foes(func(m *Robot) {
		if m.At.far(at) <= 1 {
			m.Health, m.Wait = m.Health-boltHit, quakeTime
			w.news = append(w.news, newsBoltHits)
			w.mark(m.At, HarmMark, "-"+strconv.Itoa(boltHit))
		}
	})
	w.shake(at, boltHit)
	w.sign(at, true)
}
