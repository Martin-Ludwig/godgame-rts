package main

import (
	"math"
	"strings"

	"godgame/core"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var signCells = [...]int{core.WishSign: cellWishSign, core.FoeSign: cellFoeSign, core.HomeSign: cellHomeSign}

// signs stand at the edge of the screen and point to what lies beyond it.
func (v *view) signs(p *core.Play) {
	for _, s := range p.Signs() {
		x, y := float32(s.On.X), float32(s.On.Y)
		way := math.Atan2(float64(s.At.Y*core.TileSize)-float64(p.View.Y)-float64(y), float64(s.At.X*core.TileSize)-float64(p.View.X)-float64(x))
		tip := func(angle float64, far float32) rl.Vector2 {
			return rl.Vector2{X: x + far*float32(math.Cos(way+angle)), Y: y + far*float32(math.Sin(way+angle))}
		}
		beat := float32(0)
		if s.Kind != core.HomeSign {
			beat = 2 * float32(math.Sin(float64(v.time)*5))
		}
		rl.DrawTriangle(tip(0, 28+beat), tip(-0.6, 17), tip(0.6, 17), ivory)
		v.tiles.draw(signCells[s.Kind], x-20, y-20, 40, rl.White)
		switch s.Kind {
		case core.WishSign:
			v.tiles.draw(wishCells[p.World.Village.Wish.Kind], x-11, y-11, 22, rl.White)
		case core.FoeSign:
			v.tiles.draw(cellRobot, x-12, y-13, 24, rl.White)
		case core.HomeSign:
			v.tiles.part(bigCamp, x-13, y-13, 26, 23)
		}
	}
}

// atlas shows the whole world as far as the people have seen it.
func (v *view) atlas(g *core.Game) {
	const size = core.AtlasSize
	w, a := g.Play.World, core.AtlasArea
	v.land.draw(w, rl.Rectangle{X: float32(a.X), Y: float32(a.Y), Width: float32(a.W), Height: float32(a.H)})
	at := func(p core.Place) (x, y float32) {
		return float32(a.X) + (float32(p.X)+0.5)*size, float32(a.Y) + (float32(p.Y)+0.5)*size
	}
	const letters = 20
	small := func(cell int, p core.Place) {
		x, y := at(p)
		v.tiles.part(cell, x-16, y-20, 32, 28)
	}
	for i := range w.Tiles {
		p := core.Place{X: i % core.Width, Y: i / core.Width}
		if !w.Village.Sees(p) {
			continue
		}
		x, y := at(p)
		switch t := &w.Tiles[i]; {
		case t.Plant == core.Tree:
			v.tiles.part(bigTree, x-8, y-9, 16, 14)
		case t.Thing == core.RuinThing:
			small(bigRuin, p)
		case t.Thing == core.HutThing:
			v.tiles.part(bigHut, x-10, y-12, 20, 18)
		case t.Thing == core.SpringThing:
			v.tiles.draw(cellSpring, x-7, y-7, 14, rl.White)
		}
	}
	for _, l := range w.Lairs {
		if w.Village.Sees(l.At) {
			small(bigDen+int(l.Kind), l.At)
		}
	}
	small(bigCamp, w.Village.Home)
	for _, m := range w.Raid.Robots {
		x, y := at(m.At)
		rl.DrawRectangleRec(rl.Rectangle{X: x - 4, Y: y - 4, Width: 8, Height: 8}, ink)
		rl.DrawRectangleRec(rl.Rectangle{X: x - 3, Y: y - 3, Width: 6, Height: 6}, alarm)
	}
	if wish := w.Village.Wish; wish != nil {
		x, y := at(wish.At)
		ring(x, y, 10+2*float32(math.Sin(float64(v.time)*4)), 3, gold)
	}
	s := g.Play.View
	rl.DrawRectangleLinesEx(rl.Rectangle{X: float32(a.X) + float32(s.X)*size/core.TileSize, Y: float32(a.Y) + float32(s.Y)*size/core.TileSize,
		Width: core.ScreenWidth * size / core.TileSize, Height: core.StripTop * size / core.TileSize}, 2, ivory)
	label, share, _ := strings.Cut(w.Seen(), " ")
	text(label, 24, a.Y+a.H+36, letters, faint)
	text(share, 24, a.Y+a.H+62, letters, ivory)
}
