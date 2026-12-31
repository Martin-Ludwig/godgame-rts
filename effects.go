package main

import (
	"math"
	"math/rand/v2"

	"godgame/core"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	dust  = rl.Color{R: 176, G: 142, B: 104, A: 255}
	ember = rl.Color{R: 255, G: 210, B: 90, A: 255}
	smoke = rl.Color{R: 70, G: 64, B: 80, A: 255}
	leaf  = rl.Color{R: 128, G: 190, B: 82, A: 255}
	good  = rl.Color{R: 170, G: 240, B: 130, A: 255}
)

// moteKind is the shape of a mote.
type moteKind uint8

const (
	crumb  moteKind = iota // a small square
	puff                   // a round cloud that grows
	streak                 // a line along its way
	halo                   // a ring that grows
	word                   // letters
)

// mote is something small that flies over the map for a moment. It only pleases the eye:
// core knows nothing of it, so it may use real chance.
type mote struct {
	kind      moteKind
	x, y      float32
	vx, vy    float32 // pixels in a second
	fall      float32 // how much vy grows in a second
	age, life float32 // seconds, below zero it waits
	size      float32
	color     rl.Color
	text      string
}

func spread(width float32) float32 { return (rand.Float32() - 0.5) * width }

func (v *view) throw(m mote) {
	if len(v.motes) < 400 {
		v.motes = append(v.motes, m)
	}
}

// many is how many motes there are instead of n when the device is slow.
func (v *view) many(n int) int { return n >> v.pace.Less }

// effects starts what the last deed looks like, moves everything and keeps the wind blowing.
func (v *view) effects(p *core.Play, dt float32) {
	if v.deed != p.Deed.No {
		v.deed = p.Deed.No
		x, y := (float32(p.Deed.At.X)+0.5)*core.TileSize, (float32(p.Deed.At.Y)+0.5)*core.TileSize
		if p.Deed.Matter {
			v.thud(x, y, p.Deed.Stuff)
		} else {
			[...]func(x, y float32){core.Water: v.downpour, core.Earth: v.quake, core.Fire: v.blaze, core.Air: func(x, y float32) { v.gust(x, y, p.World.Wind.Way()) }}[p.Deed.Force](x, y)
		}
	}
	row := map[core.Place]int{}
	for _, m := range p.Marks() {
		x, y := feet(m.At)
		color, size := good, float32(small)
		if m.Kind == core.HarmMark {
			color, size = alarm, large
			for range v.many(8) {
				v.throw(mote{x: x, y: y - 14, vx: spread(180), vy: -60 + spread(120), fall: 400, life: 0.4, size: 5, color: ivory})
			}
		}
		v.throw(mote{kind: word, x: x, y: y - 40 - 26*float32(row[m.At]), vy: -26, life: 1.2, size: size, color: color, text: m.Text})
		row[m.At]++
	}
	v.shake = max(v.shake-dt*14, 0)
	way := p.World.Wind.Way()
	speed := rl.Vector2{X: 24, Y: 0}
	if way != (core.Place{}) {
		speed = rl.Vector2{X: float32(way.X) * 170, Y: float32(way.Y) * 170}
		v.blow(way, dt)
	}
	v.blown.X += speed.X * dt
	v.blown.Y += speed.Y * dt
	kept := v.motes[:0]
	for _, m := range v.motes {
		if m.age += dt; m.age >= m.life {
			continue
		}
		if m.age > 0 {
			m.vy += m.fall * dt
			m.x, m.y = m.x+m.vx*dt, m.y+m.vy*dt
		}
		kept = append(kept, m)
	}
	v.motes = kept
}

// blow lets streaks and leaves fly over the whole screen as long as there is wind.
func (v *view) blow(way core.Place, dt float32) {
	v.puffs += dt * float32(v.many(28))
	for ; v.puffs >= 1; v.puffs-- {
		x, y := v.eye.X+rand.Float32()*core.ScreenWidth-float32(way.X)*200, v.eye.Y+rand.Float32()*core.StripTop-float32(way.Y)*160
		fast := 420 + spread(160)
		m := mote{kind: streak, x: x, y: y, vx: float32(way.X) * fast, vy: float32(way.Y) * fast, life: 0.8, size: 46 + spread(30), color: rl.Fade(ivory, 0.55)}
		if rand.IntN(3) == 0 {
			m.kind, m.size, m.color, m.life = crumb, 6, leaf, 1.4
			m.vx, m.vy = m.vx*0.6+spread(70), m.vy*0.6+spread(70)
		}
		v.throw(m)
	}
}

func (v *view) gust(x, y float32, way core.Place) {
	v.shake = 2
	buzz(30)
	dx, dy := float32(way.X), float32(way.Y)
	for i := range v.many(60) {
		side, back := spread(210), rand.Float32()*110
		fast := 520 + spread(260)
		v.throw(mote{kind: streak, x: x - dx*back + dy*side, y: y - dy*back + dx*side, vx: dx * fast, vy: dy * fast,
			age: -0.006 * float32(i), life: 0.45, size: 60 + spread(40), color: ivory})
	}
	for range v.many(24) {
		v.throw(mote{x: x + spread(180), y: y + spread(180), vx: dx*300 + spread(140), vy: dy*300 + spread(140), life: 0.9, size: 6, color: leaf})
	}
	for i := range 3 {
		v.throw(mote{kind: halo, x: x, y: y, vx: dx * 150, vy: dy * 150, age: -0.09 * float32(i), life: 0.5, size: 90, color: ivory})
	}
}

func (v *view) downpour(x, y float32) {
	buzz(15)
	for range v.many(90) {
		const high, fast = 150, 620
		wait, dx, dy := -rand.Float32()*0.8, spread(94), spread(94)
		v.throw(mote{kind: streak, x: x + dx, y: y + dy - high, vy: fast, age: wait, life: high / fast, size: 16, color: drops})
		if rand.IntN(2) == 0 {
			v.throw(mote{kind: halo, x: x + dx, y: y + dy, age: wait - high/fast, life: 0.3, size: 11, color: drops})
		}
	}
}

func (v *view) quake(x, y float32) {
	v.shake = 7
	buzz(70)
	for range v.many(46) {
		angle, fast := rand.Float64()*2*math.Pi, 60+rand.Float32()*120
		dx, dy := float32(math.Cos(angle)), float32(math.Sin(angle))
		v.throw(mote{kind: puff, x: x + dx*16, y: y + dy*12, vx: dx * fast, vy: dy * fast * 0.6, life: 0.7, size: 13, color: rl.Fade(dust, 0.8)})
		v.throw(mote{x: x + dx*12, y: y + dy*8, vx: dx * fast, vy: -170 - rand.Float32()*140, fall: 760, life: 0.6, size: 7, color: shade(dust, -0.3)})
	}
	for i := range 2 {
		v.throw(mote{kind: halo, x: x, y: y, age: -0.12 * float32(i), life: 0.45, size: 66, color: dust})
	}
}

func (v *view) blaze(x, y float32) {
	const falls = 0.18 // so long until the ball of fire is down
	v.shake = 5
	buzz(45)
	for i := range 14 {
		late := 0.012 * float32(i)
		v.throw(mote{kind: puff, x: x + 90, y: y - 200, vx: -90 / falls, vy: 200 / falls, age: -late, life: falls, size: 17 - float32(i), color: blend(ember, alarm, float32(i)/14)})
	}
	for range v.many(50) {
		angle, fast := rand.Float64()*2*math.Pi, 50+rand.Float32()*170
		dx, dy := float32(math.Cos(angle)), float32(math.Sin(angle))
		color := blend(ember, alarm, rand.Float32())
		v.throw(mote{x: x, y: y, vx: dx * fast, vy: dy*fast - 90, fall: 260, age: -falls, life: 0.7, size: 6, color: color})
		if rand.IntN(3) == 0 {
			v.throw(mote{kind: puff, x: x + spread(40), y: y, vx: spread(20), vy: -60, age: -falls - rand.Float32()*0.4, life: 1.1, size: 13, color: rl.Fade(smoke, 0.6)})
		}
	}
	v.throw(mote{kind: puff, x: x, y: y, age: -falls, life: 0.25, size: 44, color: rl.Fade(ember, 0.8)})
	v.throw(mote{kind: halo, x: x, y: y, age: -falls, life: 0.4, size: 62, color: alarm})
}

// thud lets matter fall down.
func (v *view) thud(x, y float32, m core.Matter) {
	color, n := dust, 14
	switch m {
	case core.Seed:
		color, n = leaf, 10
	case core.Stone, core.Ore:
		v.shake = 3
		buzz(25)
	}
	for range v.many(n) {
		v.throw(mote{kind: puff, x: x + spread(20), y: y + 8, vx: spread(130), vy: spread(40), life: 0.45, size: 9, color: rl.Fade(color, 0.8)})
	}
	v.throw(mote{kind: halo, x: x, y: y, life: 0.35, size: 40, color: gold})
}

// drawMotes paints them above everything on the map.
func (v *view) drawMotes() {
	for _, m := range v.motes {
		if m.age < 0 || !v.shows(m.x, m.y) {
			continue
		}
		part := m.age / m.life
		color := rl.Fade(m.color, float32(m.color.A)/255*(1-part*part))
		switch m.kind {
		case crumb:
			rl.DrawRectangleRec(rl.Rectangle{X: m.x - m.size/2, Y: m.y - m.size/2, Width: m.size, Height: m.size}, color)
		case puff:
			rl.DrawCircleV(rl.Vector2{X: m.x, Y: m.y}, m.size*(0.6+0.7*part), color)
		case streak:
			if fast := float32(math.Hypot(float64(m.vx), float64(m.vy))); fast > 0 {
				rl.DrawLineEx(rl.Vector2{X: m.x, Y: m.y}, rl.Vector2{X: m.x - m.vx/fast*m.size, Y: m.y - m.vy/fast*m.size}, 3, color)
			}
		case halo:
			ring(m.x, m.y, 4+m.size*part, 4, color)
		case word:
			x, y := int32(m.x), int32(m.y)
			centered(m.text, x+2, y+2, int32(m.size), rl.Fade(ink, 1-part*part))
			centered(m.text, x, y, int32(m.size), color)
		}
	}
}

// arrow points from the middle x, y along the way. Long is its whole length.
func arrow(x, y float32, way core.Place, long float32, c rl.Color) {
	dx, dy := float32(way.X), float32(way.Y)
	at := func(along, side float32) rl.Vector2 {
		return rl.Vector2{X: x + dx*along - dy*side, Y: y + dy*along + dx*side}
	}
	rl.DrawLineEx(at(-long/2, 0), at(long*0.1, 0), long/5, c)
	rl.DrawTriangle(at(long/2, 0), at(0, -long*0.35), at(0, long*0.35), c)
}

// weathervane shows on the map where the wind blows to and how much of it is left.
func (v *view) weathervane(p *core.Play) {
	w := p.World
	if w.Wind == core.Calm {
		return
	}
	const x, wide, high = 6, 88, 44
	y := int32(6)
	if _, _, teaches := p.Lesson(); teaches {
		y += core.LessonArea.H
	}
	rl.DrawRectangle(x, y, wide, high, rl.Fade(ink, 0.8))
	v.tiles.draw(cellAir, x+4, float32(y)+3, 32, rl.White)
	beat := 2 * float32(math.Sin(float64(v.time)*8))
	way := w.Wind.Way()
	arrow(x+62+beat*float32(way.X), float32(y)+19+beat*float32(way.Y), way, 32, gold)
	rl.DrawRectangle(x+4, y+high-6, int32((wide-8)*w.WindPart()), 3, gold)
}
