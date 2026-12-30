package main

import (
	"math"

	"godgame/core"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The rules know only tiles, but nobody should see them. So the land is painted here,
// pixel by pixel: every tile is a height, the heights between the middles of the tiles
// flow into each other, and a noise bends all lines. Where the height crosses a step the
// coast begins, or the meadow, or the rock. Only tiles that change are painted again.
const (
	grain  = core.TileSize / 2 // pixels of the land along a tile, each is shown twice as large
	landW  = core.Width * grain
	landH  = core.Height * grain
	patch  = 256
	border = 6 // pixels around a tile that its colors depend on
	inside = grain + 2*border

	beachStep  = 0.5
	meadowStep = 1.45
	rockStep   = 2.5
	cliff      = 5 // pixels that a rock stands above the meadow

	mostPaint = 14 // tiles in one picture, the others follow in the next
)

// look is all of a tile that its picture depends on.
type look struct {
	ground core.Ground
	wet    int8
	puddle bool
	unseen uint8 // 0: the people were there, 1: they see it from afar, 2: mist
}

type terrain struct {
	world   *core.World
	looks   [core.Width * core.Height]look
	depth   [core.Width * core.Height]float32 // of the sea, by the distance to the land
	dirty   [core.Width * core.Height]bool
	next    int                       // where the search for dirty tiles goes on
	bend    [2][patch * patch]float32 // the noise repeats after a patch
	spots   [patch * patch]float32    // rough, -1 to 1
	pixels  [grain * grain]rl.Color
	texture rl.Texture2D
}

func newTerrain() *terrain {
	t := &terrain{}
	for y := range patch {
		for x := range patch {
			i := y*patch + x
			n := func(cells, salt int) float32 { // so many along a patch
				return noise(float32(x)*float32(cells)/patch, float32(y)*float32(cells)/patch, cells, salt)
			}
			t.bend[0][i] = 0.27*n(20, 1) + 0.09*n(50, 2)
			t.bend[1][i] = 0.27*n(20, 3) + 0.09*n(50, 4)
			t.spots[i] = 0.6*n(25, 5) + 0.4*n(66, 6)
		}
	}
	return t
}

// draw paints what has changed and shows the land.
func (t *terrain) draw(w *core.World, to rl.Rectangle) {
	if t.texture.ID == 0 {
		image := rl.GenImageColor(landW, landH, ink)
		t.texture = rl.LoadTextureFromImage(image)
		rl.UnloadImage(image)
	}
	most := mostPaint
	if t.world != w {
		t.world, most = w, len(t.dirty)
		for i := range t.dirty {
			t.dirty[i] = true
		}
	}
	t.notice(w)
	for range t.dirty {
		i := t.next
		t.next = (t.next + 1) % len(t.dirty)
		if !t.dirty[i] {
			continue
		}
		t.dirty[i] = false
		x, y := i%core.Width, i/core.Width
		t.paint(x, y)
		rl.UpdateTextureRec(t.texture, rl.Rectangle{X: float32(x * grain), Y: float32(y * grain), Width: grain, Height: grain}, t.pixels[:])
		if most--; most == 0 {
			break
		}
	}
	rl.DrawTexturePro(t.texture, rl.Rectangle{Width: landW, Height: landH}, to, rl.Vector2{}, 0, rl.White)
}

// notice compares the world with what was painted. A tile shines into its neighbors.
func (t *terrain) notice(w *core.World) {
	moved := false
	for i := range w.Tiles {
		tile, p := &w.Tiles[i], core.Place{X: i % core.Width, Y: i / core.Width}
		now := look{ground: tile.Ground, wet: int8(tile.Wet / 8), puddle: tile.Puddle() && tile.Ground != core.Sea}
		if !w.Village.Sees(p) {
			now.unseen = 2
		} else if !w.Village.Knows(p) {
			now.unseen = 1
		}
		if now == t.looks[i] {
			continue
		}
		reach := 1
		if now.ground != t.looks[i].ground { // it also changes how deep the sea is
			reach, moved = 4, true
		}
		t.looks[i] = now
		for y := max(p.Y-reach, 0); y <= min(p.Y+reach, core.Height-1); y++ {
			for x := max(p.X-reach, 0); x <= min(p.X+reach, core.Width-1); x++ {
				t.dirty[y*core.Width+x] = true
			}
		}
	}
	if moved {
		t.sound()
	}
}

// sound measures how deep the sea is: 0 at the land, 1 three tiles away from it.
func (t *terrain) sound() {
	for i := range t.depth {
		near := float32(3)
		for y := i/core.Width - 2; y <= i/core.Width+2; y++ {
			for x := i%core.Width - 2; x <= i%core.Width+2; x++ {
				if x >= 0 && y >= 0 && x < core.Width && y < core.Height && t.looks[y*core.Width+x].ground != core.Sea {
					near = min(near, float32(max(abs(x-i%core.Width), abs(y-i/core.Width))))
				}
			}
		}
		t.depth[i] = near / 3
	}
}

// spot is a point of the land between the middles of four tiles.
type spot struct {
	tiles  [4]int
	fx, fy float32
}

func (t *terrain) at(x, y int) spot {
	i := inPatch(x, y)
	fx := (float32(x)+0.5)/grain - 0.5 + t.bend[0][i]
	fy := (float32(y)+0.5)/grain - 0.5 + t.bend[1][i]
	left, top := int(math.Floor(float64(fx))), int(math.Floor(float64(fy)))
	x0, x1 := min(max(left, 0), core.Width-1), min(max(left+1, 0), core.Width-1)
	y0, y1 := min(max(top, 0), core.Height-1), min(max(top+1, 0), core.Height-1)
	return spot{[4]int{y0*core.Width + x0, y0*core.Width + x1, y1*core.Width + x0, y1*core.Width + x1}, fx - float32(left), fy - float32(top)}
}

// inPatch is where the noise for a pixel stands.
func inPatch(x, y int) int { return (y&(patch-1))*patch + x&(patch-1) }

func (s spot) mix(a, b, c, d float32) float32 {
	top, low := a+(b-a)*s.fx, c+(d-c)*s.fx
	return top + (low-top)*s.fy
}

// steep makes the way from one tile to the next short, so that its middle stays its own.
func (s spot) steep() spot {
	s.fx, s.fy = smooth((s.fx-0.5)*1.1+0.5), smooth((s.fy-0.5)*1.1+0.5)
	return s
}

func (t *terrain) height(s spot) float32 {
	g := func(i int) float32 { return float32(t.looks[s.tiles[i]].ground) }
	return s.mix(g(0), g(1), g(2), g(3))
}

func share(yes bool) float32 {
	if yes {
		return 1
	}
	return 0
}

// The colors of the land.
var (
	deepSea   = rl.Color{R: 30, G: 66, B: 128, A: 255}
	shallow   = rl.Color{R: 62, G: 132, B: 186, A: 255}
	surf      = rl.Color{R: 172, G: 218, B: 226, A: 255}
	beach     = rl.Color{R: 224, G: 200, B: 142, A: 255}
	wetBeach  = rl.Color{R: 184, G: 156, B: 110, A: 255}
	dryGrass  = rl.Color{R: 162, G: 160, B: 86, A: 255}
	grass     = rl.Color{R: 98, G: 152, B: 74, A: 255}
	lushGrass = rl.Color{R: 58, G: 122, B: 74, A: 255}
	mountain  = rl.Color{R: 128, G: 126, B: 138, A: 255}
	cliffSide = rl.Color{R: 74, G: 68, B: 86, A: 255}
	fog       = rl.Color{R: 44, G: 42, B: 66, A: 255}
	paleFog   = rl.Color{R: 66, G: 64, B: 92, A: 255}
	pond      = rl.Color{R: 72, G: 134, B: 206, A: 255}
)

// paint fills pixels with the picture of one tile. The light comes from the upper left.
func (t *terrain) paint(tx, ty int) {
	var spots [inside * inside]spot
	var heights [inside * inside]float32
	x0, y0 := tx*grain-border, ty*grain-border
	if t.hidden(tx, ty) {
		for i := range t.pixels {
			t.pixels[i] = t.mist(tx*grain+i%grain, ty*grain+i/grain)
		}
		return
	}
	for i := range heights {
		spots[i] = t.at(x0+i%inside, y0+i/inside)
		heights[i] = t.height(spots[i].steep())
	}
	for i := range t.pixels {
		x, y := i%grain, i/grain
		at := (y+border)*inside + x + border
		t.pixels[i] = t.color(tx*grain+x, ty*grain+y, spots[at], heights[:], at)
	}
}

// hidden reports whether nothing of a tile can be seen.
func (t *terrain) hidden(tx, ty int) bool {
	for y := max(ty-1, 0); y <= min(ty+1, core.Height-1); y++ {
		for x := max(tx-1, 0); x <= min(tx+1, core.Width-1); x++ {
			if t.looks[y*core.Width+x].unseen < 2 {
				return false
			}
		}
	}
	return true
}

func (t *terrain) mist(x, y int) rl.Color {
	return blend(fog, paleFog, steps(0.5+0.5*t.spots[inPatch(x/2, y)], 5))
}

func (t *terrain) color(x, y int, s spot, heights []float32, at int) rl.Color {
	i := inPatch(x, y)
	h, rough, dot := heights[at], t.spots[i], hash(x, y, 9)
	above := func(step float32, far int) int { // how far above a higher place begins, 0 for none
		for k := 1; k <= far; k++ {
			if heights[at-k*inside] >= step {
				return k
			}
		}
		return 0
	}
	var c rl.Color
	soft := s.steep()
	switch {
	case h < beachStep:
		deep := s.mix(t.depth[s.tiles[0]], t.depth[s.tiles[1]], t.depth[s.tiles[2]], t.depth[s.tiles[3]])
		c = blend(shallow, deepSea, steps(deep*1.5-0.25+0.12*rough, 7))
		if h > 0.3+0.08*rough {
			c = blend(c, surf, 0.35)
		}
		if h > 0.42 {
			c = surf
		}
		if above(rockStep, cliff) > 0 {
			c = cliffSide
		} else if above(beachStep, 2) > 0 {
			c = wetBeach
		}
	case h >= rockStep:
		slope := rough - t.spots[inPatch(x-1, y-1)]
		c = shade(mountain, steps(0.5+slope*1.3, 6)*0.5-0.25+0.05*(dot-0.5))
		if heights[at-inside] < rockStep || heights[at-1] < rockStep {
			c = shade(mountain, 0.32) // the edge that catches the light
		} else if heights[at+inside] < rockStep {
			c = shade(mountain, -0.2)
		}
	default:
		look := func(i int) *look { return &t.looks[s.tiles[i]] }
		if h < meadowStep {
			c = blend(wetBeach, beach, steps((h-beachStep)*3.5+0.3*rough, 4))
			if dot > 0.93 {
				c = shade(c, -0.1)
			}
		} else {
			wet := s.mix(float32(look(0).wet), float32(look(1).wet), float32(look(2).wet), float32(look(3).wet)) * 8 / 100
			wet = steps(wet+0.13*rough, 12)
			if wet < 0.4 {
				c = blend(dryGrass, grass, wet/0.4)
			} else {
				c = blend(grass, lushGrass, (wet-0.4)/0.6)
			}
			switch blade := hash(x, y/2, 11); { // blades of grass are two pixels high
			case blade > 0.955:
				c = shade(c, 0.16)
			case blade < 0.045:
				c = shade(c, -0.12)
			case blade > 0.5 && blade < 0.5+0.004*wet && y%2 == 0:
				c = ivory // a flower
			}
		}
		water := soft.mix(share(look(0).puddle), share(look(1).puddle), share(look(2).puddle), share(look(3).puddle)) + 0.15*rough
		if water > 0.62 {
			c = pond
			if water > 0.85 && dot > 0.95 {
				c = shade(pond, 0.3)
			}
		} else if water > 0.52 {
			c = shade(c, -0.22)
		}
		if k := above(rockStep, cliff); k > 0 {
			c = shade(cliffSide, 0.12*hash(x, 0, 13)-0.03*float32(k))
		} else if heights[at-1] >= rockStep || heights[at-inside-2] >= rockStep || above(rockStep, border) > 0 {
			c = shade(c, -0.25) // its shadow
		}
	}
	unseen := func(from uint8) float32 {
		u := func(i int) float32 { return share(t.looks[s.tiles[i]].unseen >= from) }
		return s.mix(u(0), u(1), u(2), u(3))
	}
	c = blend(c, ink, 0.3*smooth(unseen(1))) // seen from afar only
	if hidden := unseen(2); hidden > 0 {
		c = blend(c, t.mist(x, y), smooth(1.5*hidden+0.3*rough))
	}
	return c
}

func abs(a int) int { return max(a, -a) }

func smooth(a float32) float32 {
	a = min(max(a, 0), 1)
	return a * a * (3 - 2*a)
}

// steps rounds, because pixels look better with few colors.
func steps(a float32, count int) float32 {
	return float32(int(min(max(a, 0), 1)*float32(count)+0.5)) / float32(count)
}

func blend(a, b rl.Color, part float32) rl.Color {
	mix := func(a, b uint8) uint8 { return uint8(float32(a) + (float32(b)-float32(a))*part) }
	return rl.Color{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: 255}
}

// shade makes a color lighter, or darker below 0.
func shade(c rl.Color, by float32) rl.Color {
	if by < 0 {
		return blend(c, ink, -by)
	}
	return blend(c, rl.White, by)
}

// hash is a number from 0 to 1 that is always the same for the same place.
func hash(x, y, salt int) float32 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(salt)*2246822519
	h = (h ^ h>>13) * 1274126177
	return float32((h^h>>16)&0xffff) / 0xffff
}

// noise goes smoothly from cell to cell, from -1 to 1, and begins again after so many.
func noise(x, y float32, cells, salt int) float32 {
	x0, y0 := int(x), int(y)
	x1, y1 := (x0+1)%cells, (y0+1)%cells
	s := spot{fx: smooth(x - float32(x0)), fy: smooth(y - float32(y0))}
	return 2*s.mix(hash(x0, y0, salt), hash(x1, y0, salt), hash(x0, y1, salt), hash(x1, y1, salt)) - 1
}
