package main

import (
	"math"

	"godgame/core"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// emblem is how an icon of the guide looks: a cell, a large picture or a piece of land.
type emblem struct {
	cell int // -1 for none
	big  int // -1 for none
	land rl.Color
}

func small16(cell int) emblem      { return emblem{cell: cell, big: -1} }
func large32(big int) emblem       { return emblem{cell: -1, big: big} }
func ground(color rl.Color) emblem { return emblem{cell: -1, big: -1, land: color} }

var emblems = map[core.Icon]emblem{
	core.WaterIcon: small16(cellWater), core.EarthIcon: small16(cellEarth), core.FireIcon: small16(cellFire), core.AirIcon: small16(cellAir),
	core.SeedIcon: small16(cellSeed), core.SoilIcon: small16(cellSoil), core.StoneIcon: small16(cellStone), core.OreIcon: small16(cellOre),
	core.SeaIcon: ground(shallow), core.SandIcon: ground(beach), core.MeadowIcon: ground(grass), core.RockIcon: ground(mountain),
	core.PondIcon: ground(pond), core.MistIcon: ground(paleFog),
	core.SproutIcon: small16(cellSprout), core.TreeIcon: large32(bigTree), core.FruitIcon: small16(cellFruit),
	core.CloudIcon: large32(bigCloud), core.StormIcon: large32(bigStorm),
	core.CampIcon: large32(bigCamp), core.HutIcon: large32(bigHut), core.StatueIcon: large32(bigStatue3), core.PersonIcon: small16(cellPerson),
	core.StoneGolemIcon: small16(cellStoneGolem), core.OreGolemIcon: small16(cellOreGolem),
	core.MachineIcon: small16(cellRobot), core.WolfIcon: small16(cellWolf), core.OrcIcon: small16(cellOrc),
	core.DenIcon: large32(bigDen), core.FortressIcon: large32(bigFortress), core.RuinIcon: large32(bigRuin),
	core.WishIcon: {cell: -1, big: -1}, core.HeartIcon: small16(cellHeart), core.FearIcon: small16(cellFlee),
}

func (v *view) emblem(icon core.Icon, x, y float32) {
	const size = 96
	area := rl.Rectangle{X: x - size/2, Y: y - size/2, Width: size, Height: size}
	rl.DrawRectangleRec(area, lit)
	e := emblems[icon]
	switch {
	case icon == core.WishIcon:
		ring(x, y, 30+2*float32(math.Sin(float64(v.time)*4)), 6, gold)
	case e.cell >= 0:
		v.tiles.draw(e.cell, x-32, y-32, 64, rl.White)
	case e.big >= 0:
		v.tiles.part(e.big, x-44, y-39, 88, 77)
	default:
		rl.DrawRectangleRec(rl.Rectangle{X: area.X + 8, Y: area.Y + 8, Width: size - 16, Height: size - 16}, e.land)
		for i := range 9 { // some grains, so that it looks like land
			gx, gy := area.X+14+hash(i, int(icon), 90)*62, area.Y+14+hash(i, int(icon), 91)*62
			rl.DrawRectangleRec(rl.Rectangle{X: gx, Y: gy, Width: 8, Height: 4}, shade(e.land, 0.2-0.4*float32(i%2)))
		}
	}
}

// index shows every page as a tile: above what goes together, below what comes out.
func (v *view) index(m *core.Menu) {
	for i, page := range core.Guide {
		a := m.Buttons[i].Area
		back := panel
		if i == m.Selected {
			back = lit
		}
		plate(a, back)
		if i == m.Selected && !onlyTouch() {
			rl.DrawRectangleLinesEx(rl.Rectangle{X: float32(a.X), Y: float32(a.Y), Width: float32(a.W), Height: float32(a.H)}, 3, gold)
		}
		x, y := float32(a.X+a.W/2), float32(a.Y)
		v.tiny(page.Icons[0], x-18, y+23, 30)
		v.tiny(page.Icons[1], x+18, y+23, 30)
		v.tiny(page.Icons[2], x, y+57, 36)
	}
	v.buttons(m, len(core.Guide))
}

// tiny is an emblem without its plate.
func (v *view) tiny(icon core.Icon, x, y, size float32) {
	e := emblems[icon]
	switch {
	case icon == core.WishIcon:
		ring(x, y, size*0.4, 4, gold)
	case e.cell >= 0:
		v.tiles.draw(e.cell, x-size/2, y-size/2, size, rl.White)
	case e.big >= 0:
		v.tiles.part(e.big, x-size/2, y-size*0.44, size, size*0.88)
	default:
		rl.DrawRectangleRec(rl.Rectangle{X: x - size*0.4, Y: y - size*0.4, Width: size * 0.8, Height: size * 0.8}, e.land)
	}
}

// guide shows a page: what goes together, what comes out, and why.
func (v *view) guide(g *core.Game) {
	const middle = core.ScreenWidth / 2
	page := g.Page()
	centered(g.PageNumber(), middle, 14, small, faint)
	centered(page.Title, middle, 42, 40, gold)
	const y = 150
	for i, icon := range page.Icons {
		v.emblem(icon, float32(middle+(i-1)*180), y)
	}
	if page.Combo {
		rl.DrawRectangle(middle-90-14, y-3, 28, 6, ivory)
		rl.DrawRectangle(middle-90-3, y-14, 6, 28, ivory)
		rl.DrawRectangle(middle+90-16, y-3, 20, 6, ivory)
		rl.DrawTriangle(rl.Vector2{X: middle + 90 + 2, Y: y - 13}, rl.Vector2{X: middle + 90 + 2, Y: y + 13}, rl.Vector2{X: middle + 90 + 18, Y: y}, ivory)
	}
	for i, line := range wrap(page.Text, small, 580) {
		centered(line, middle, int32(224+i*30), small, ivory)
	}
	if showsKeys {
		padKey("L1", 40, 24)
		padKey("R1", core.ScreenWidth-40, 24)
	}
}

// lesson says above the map what to do and lets the right button glow.
func (v *view) lesson(p *core.Play) {
	heading, words, ok := p.Lesson()
	if !ok {
		return
	}
	a := core.LessonArea
	rl.DrawRectangle(a.X, a.Y, a.W, a.H, rl.Fade(ink, 0.88))
	rl.DrawRectangle(a.X, a.Y+a.H-3, a.W, 3, gold)
	text(heading, 12, 8, small, gold)
	for i, line := range wrap(words, small, core.LessonArea.W-24) {
		text(line, 12, int32(32+i*24), small, ivory)
	}
	if hint, ok := p.Hint(); ok {
		beat := 0.5 + 0.5*float32(math.Sin(float64(v.time)*6))
		rl.DrawRectangleLinesEx(rl.Rectangle{X: float32(hint.X), Y: float32(hint.Y), Width: float32(hint.W), Height: float32(hint.H)}, 5, rl.Fade(gold, 0.35+0.65*beat))
	}
}
