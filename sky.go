package main

import (
	"math"

	"godgame/core"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	wishCells = [...]int{core.RainWish: cellWater, core.SeedWish: cellSeed, core.HutWish: cellStone, core.GolemWish: cellOre}
	drops     = rl.Color{R: 170, G: 208, B: 246, A: 255}
	lightning = rl.Color{R: 255, G: 248, B: 200, A: 255}
)

// wish shows in a golden ring where somebody prays and what for.
func (v *view) wish(w *core.World) {
	wish := w.Village.Wish
	if wish == nil {
		return
	}
	x, y := (float32(wish.At.X)+0.5)*core.TileSize, (float32(wish.At.Y)+0.5)*core.TileSize
	beat := float32(math.Sin(float64(v.time) * 4))
	ring(x, y, 19+2*beat, 6, ink)
	ring(x, y, 18+2*beat, 4, gold)
	if y += 2 * beat; wish.At.Y < 2 { // above the map there is no room
		y += 78
	}
	v.tiles.draw(cellBubble, x-24, y-64, 48, rl.White)
	v.tiles.draw(wishCells[wish.Kind], x-13, y-59, 26, rl.White)
}

// sky draws the cloud with its rain and the lightning.
func (v *view) sky(w *core.World) {
	const size = core.TileSize
	if w.Cloud != nil {
		cx, cy := w.Cloud.Over()
		x, y := (cx+0.5)*size, (cy+0.5)*size
		cell := bigCloud
		if w.Cloud.Storm {
			cell = bigStorm
		}
		count := 26
		if v.pace.Less == 2 {
			count = 10
		}
		for i := range count {
			fall := float32(math.Mod(float64(v.time*2.2+hash(i, 0, 60)), 1))
			dx := 150 * (hash(i, 1, 60) - 0.5)
			rl.DrawRectangleRec(rl.Rectangle{X: x + dx, Y: y - 50 + 85*fall + 30*(hash(i, 2, 60)-0.5), Width: 2, Height: 9}, rl.Fade(drops, 0.8*(1-fall*fall)))
		}
		for i, at := range [...]rl.Vector2{{X: -52, Y: -4}, {X: 50, Y: -2}, {X: -20, Y: -22}, {X: 24, Y: -18}, {X: 0, Y: 4}} {
			sway := 3 * float32(math.Sin(float64(v.time)+float64(i)))
			v.tiles.big(cell, x+at.X+sway, y+at.Y-34, rl.Color{R: 255, G: 255, B: 255, A: 225})
		}
	}
	if since := w.Tick - w.Bolt.Tick; w.Bolt.Tick > 0 && since < 4 {
		x, y := (float32(w.Bolt.At.X)+0.5)*size, (float32(w.Bolt.At.Y)+0.6)*size
		from := rl.Vector2{X: x + 14, Y: y - 110}
		for i := range 5 {
			to := rl.Vector2{X: x + 14*float32(1-2*((i+1)%2))*float32(4-i)/3, Y: y - 110 + 22*float32(i+1)}
			rl.DrawLineEx(from, to, 7, rl.Fade(gold, 0.6))
			rl.DrawLineEx(from, to, 3, lightning)
			from = to
		}
		ring(x, y, 10+6*float32(since), 4, lightning)
	}
}
