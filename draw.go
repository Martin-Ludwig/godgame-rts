package main

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"godgame/core"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	ink   = rl.Color{R: 24, G: 20, B: 37, A: 255}
	panel = rl.Color{R: 44, G: 38, B: 62, A: 255}
	lit   = rl.Color{R: 72, G: 62, B: 98, A: 255}
	ivory = rl.Color{R: 250, G: 244, B: 228, A: 255}
	faint = rl.Color{R: 184, G: 176, B: 200, A: 255}
	gold  = rl.Color{R: 250, G: 196, B: 80, A: 255}
	alarm = rl.Color{R: 255, G: 122, B: 38, A: 255}
	magic = rl.Color{R: 84, G: 240, B: 226, A: 255}
)

// The pictures of what the hands hold and of what lies on the ground.
var (
	forceCells  = [...]int{core.Water: cellWater, core.Earth: cellEarth, core.Fire: cellFire, core.Air: cellAir}
	matterCells = [...]int{core.Seed: cellSeed, core.Soil: cellSoil, core.Stone: cellStone, core.Ore: cellOre}
	thingCells  = [...]int{core.StoneThing: cellStone, core.OreThing: cellOre, core.SpringThing: cellSpring}
)

// The sizes of the letters. The font has pixels, so they are multiples of 10.
const (
	small = 20
	large = 30
	huge  = 60
)

// view draws the game. It only reads core.
type view struct {
	tiles tiles
	land  *terrain
	stand []sprite // everything on the land in this picture
	pace  core.Pace
	eye   rl.Vector2  // the upper left corner of the screen on the map, it follows the game smoothly
	time  float32     // seconds, for everything that moves
	other *core.World // behind the title while there is no world yet

	deed  int // the last one that was shown
	flash float32
}

func newView() *view { return &view{other: core.NewWorld(7), land: newTerrain()} }

func (v *view) draw(g *core.Game, dt time.Duration) {
	v.time += float32(dt.Seconds())
	rl.ClearBackground(ink)
	if g.Menu == nil {
		v.pace.Tick(dt)
		v.follow(g.Play, float32(dt.Seconds()))
		v.world(g.Play.World, g.Play.Part(), func() { v.cursor(g.Play, float32(dt.Seconds())) })
		v.signs(g.Play)
		v.bar(g)
		v.lesson(g.Play)
		return
	}
	world := v.other
	if g.Play != nil {
		world = g.Play.World
		v.follow(g.Play, 1)
	} else {
		v.eye = rl.Vector2{X: float32(world.Village.Home.X*core.TileSize) - 320, Y: float32(world.Village.Home.Y*core.TileSize) - 160}
	}
	if g.Screen == core.AtlasScreen {
		v.atlas(g)
		v.menu(g.Menu)
		return
	}
	v.world(world, 0, func() {})
	rl.DrawRectangle(0, 0, core.ScreenWidth, core.ScreenHeight, rl.Fade(ink, shadeOf(g.Screen)))
	v.heading(g)
	v.menu(g.Menu)
}

// sprite is something that stands on the land. What is further down stands in front.
type sprite struct {
	x, y   float32 // the middle of its feet
	cell   int
	big    bool
	shadow float32 // its width, 0 for none
	fruit  int     // on a tree
	fire   bool
	alive  bool

	carries, thought, health int // -1 for none
}

func thing(cell int, x, y, shadow float32) sprite {
	return sprite{cell: cell, x: x, y: y, shadow: shadow, carries: -1, thought: -1, health: -1}
}

func (v *view) add(s sprite) {
	if v.shows(s.x, s.y) {
		v.stand = append(v.stand, s)
	}
}

// feet is where somebody stands on a tile.
func feet(p core.Place) (x, y float32) {
	return (float32(p.X) + 0.5) * core.TileSize, (float32(p.Y) + 0.85) * core.TileSize
}

// follow moves the eye to where the game looks. Only whole pixels of the pictures.
func (v *view) follow(p *core.Play, dt float32) {
	way := rl.Vector2{X: float32(p.View.X) - v.eye.X, Y: float32(p.View.Y) - v.eye.Y}
	if far := way.X*way.X + way.Y*way.Y; far > 400*400 || far < 2 {
		v.eye = rl.Vector2{X: float32(p.View.X), Y: float32(p.View.Y)}
		return
	}
	part := min(dt*20, 1)
	v.eye = rl.Vector2{X: v.eye.X + way.X*part, Y: v.eye.Y + way.Y*part}
}

// shows reports whether something at a point of the map is on the screen, or nearly.
func (v *view) shows(x, y float32) bool {
	const edge = 70
	return x > v.eye.X-edge && y > v.eye.Y-edge && x < v.eye.X+core.ScreenWidth+edge && y < v.eye.Y+core.StripTop+edge
}

// visible calls back for every tile on the screen, with some around it.
func (v *view) visible(do func(p core.Place)) {
	left, top := int(v.eye.X)/core.TileSize-1, int(v.eye.Y)/core.TileSize-1
	for y := max(top, 0); y < min(top+16, core.Height); y++ {
		for x := max(left, 0); x < min(left+23, core.Width); x++ {
			do(core.Place{X: x, Y: y})
		}
	}
}

// world draws the map and what comes on top of it. Part of the current tick has passed.
func (v *view) world(w *core.World, part float32, top func()) {
	at := rl.Vector2{X: float32(math.Round(float64(v.eye.X))), Y: float32(math.Round(float64(v.eye.Y)))}
	rl.BeginMode2D(rl.Camera2D{Target: at, Zoom: 1})
	defer rl.EndMode2D()
	defer top()
	v.land.draw(w, rl.Rectangle{Width: core.Width * core.TileSize, Height: core.Height * core.TileSize})
	if v.pace.Less < 2 {
		v.waves(w)
	}
	v.coming(w)
	v.stand = v.stand[:0]
	v.visible(func(p core.Place) {
		if w.Village.Sees(p) {
			v.tile(w, p)
		}
	})
	v.lairs(w, part)
	x, y := feet(w.Village.Home)
	camp := thing(bigCamp, x, y+4, 64)
	camp.big, camp.alive = true, true
	v.add(camp)
	v.golems(w, part)
	v.people(w, part)
	v.raid(w, part)
	slices.SortStableFunc(v.stand, func(a, b sprite) int { return cmp.Compare(a.y, b.y) })
	for _, s := range v.stand {
		if s.shadow > 0 {
			v.tiles.draw(cellShadow, s.x-s.shadow/2, s.y-s.shadow/2-2, s.shadow, rl.White)
		}
	}
	for _, s := range v.stand {
		v.sprite(s)
	}
	v.magic(w)
	for _, s := range v.stand { // nothing hides what somebody thinks
		if s.thought >= 0 {
			v.tiles.draw(s.thought, s.x-12, s.y-56, 24, rl.White)
		}
		if s.health >= 0 {
			health(s.x-16, s.y-30, s.health)
		}
	}
	if v.pace.Less < 1 {
		v.clouds(w.Wind)
	}
	v.wish(w)
	v.sky(w)
}

func (v *view) sprite(s sprite) {
	const size = core.TileSize
	if s.big {
		tint := rl.White
		if s.cell <= bigFir && v.hides(s) {
			tint.A = 130
		}
		v.tiles.big(s.cell, s.x, s.y, tint)
	} else if s.cell >= 0 {
		v.tiles.draw(s.cell, s.x-size/2, s.y-size+2, size, rl.White)
	}
	if s.fruit > 0 {
		v.tiles.draw(cellFruit+min(s.fruit, 2)-1, s.x-16, s.y-46, size, rl.White)
	}
	if s.carries >= 0 {
		v.tiles.draw(s.carries, s.x-4, s.y-20, size/2, rl.White)
	}
	if s.fire {
		flame := cellFire + int(v.time*6+s.x)%2
		if s.big {
			v.tiles.draw(flame, s.x-24, s.y-46, 48, rl.White)
		} else {
			v.tiles.draw(flame, s.x-size/2, s.y-size+4, size, rl.White)
		}
	}
}

// hides tells whether somebody is behind a tree.
func (v *view) hides(tree sprite) bool {
	return slices.ContainsFunc(v.stand, func(s sprite) bool {
		return s.alive && s.y < tree.y && s.y > tree.y-46 && s.x > tree.x-24 && s.x < tree.x+24
	})
}

// tile adds what grows, lies and burns on it. Plants do not stand in rows.
func (v *view) tile(w *core.World, p core.Place) {
	t := w.At(p)
	x, y := feet(p)
	aside, down := x+10*hash(p.X, p.Y, 21)-5, y+10*hash(p.X, p.Y, 22)-6
	s := thing(-1, aside, down, 0)
	switch t.Plant {
	case core.SeedPlant:
		s.cell = cellSeed
	case core.Sprout:
		s.cell, s.shadow = cellSprout, 20
	case core.Tree:
		s.cell, s.big, s.shadow, s.fruit = bigTree+int(3*hash(p.X, p.Y, 23))%3, true, 44, t.Fruit
	}
	s.fire = t.Fire > 0
	if s.cell >= 0 || s.fire {
		v.add(s)
	}
	switch t.Thing {
	case core.NoThing:
	case core.SpringThing:
		v.add(thing(cellSpring, x, y, 0))
	case core.SiteThing:
		s := thing(cellSite, x, y, 34)
		if site := w.Village.Site; site != nil {
			s.health = int(100 * site.Done())
		}
		v.add(s)
	case core.LairThing: // it belongs to its lair
	case core.RuinThing:
		s := thing(bigRuin, x, y+4, 56)
		s.big = true
		v.add(s)
	case core.HutThing, core.StatueThing:
		s := thing(bigHut, x, y+4, 52)
		if t.Thing == core.StatueThing {
			s.cell = bigStatue + max(w.Village.Praise(), 1) - 1
		}
		s.big, s.alive = true, true
		v.add(s)
	default:
		if t.Ground == core.Rock { // it lay there before anybody came
			x, y = aside, down+3
		}
		v.add(thing(thingCells[t.Thing], x, y, 34))
	}
}

// waves are glints that come and go on the sea.
func (v *view) waves(w *core.World) {
	v.visible(func(p core.Place) {
		x, y := p.X, p.Y
		if w.At(p).Ground != core.Sea || !w.Village.Sees(p) {
			return
		}
		turn := v.time*0.25 + hash(x, y, 31)
		round := int(turn)
		if hash(x, y, 32+round) > 0.6 {
			return
		}
		strength := float32(math.Sin(float64(turn-float32(round)) * math.Pi))
		px := float32(x*core.TileSize) + 20*hash(x, y, 50+round) + 6*(turn-float32(round))
		py := float32(y*core.TileSize) + 4 + 22*hash(x, y, 70+round)
		glint := rl.Fade(surf, 0.45*strength)
		rl.DrawRectangleRec(rl.Rectangle{X: px, Y: py, Width: 8, Height: 2}, glint)
		rl.DrawRectangleRec(rl.Rectangle{X: px + 6, Y: py + 2, Width: 6, Height: 2}, glint)
	})
}

// people walk smoothly between the tiles. Above them stands what they are after.
func (v *view) people(w *core.World, part float32) {
	for _, p := range w.Village.People {
		x, y, step := v.between(p.From, p.At, p.Step, p.Long, part)
		s := thing(cellPerson+step, x+float32(p.ID*7%13)-6, y+float32(p.ID*5%9)-6, 26) // side by side on the same tile
		s.alive = true
		if p.Child() {
			s.cell, s.shadow = cellChild+step, 20
		}
		if p.Fruit {
			s.carries = cellFruit
		}
		switch p.Goal {
		case core.Flee:
			s.thought = cellFlee
		case core.Drink:
			s.thought = cellThirst
		case core.Eat:
			s.thought = cellHunger
		case core.Look:
			s.thought = cellLook
		}
		if w.Village.Joy > 0 { // they jump
			s.thought = cellHeart
			s.y -= 4 * float32(math.Abs(math.Sin(float64(v.time)*8+float64(p.ID))))
		}
		if p.Health < 90 {
			s.health = p.Health
		}
		v.add(s)
	}
}

func (v *view) golems(w *core.World, part float32) {
	for _, g := range w.Village.Golems {
		x, y, foot := v.between(g.From, g.At, g.Step, g.Long, part)
		s := thing(cellStoneGolem+2*int(g.Clay)+foot, x+float32(g.ID*5%9)-4, y, 36)
		s.alive = true
		if g.Health < 100 {
			s.health = g.Health
		}
		v.add(s)
	}
}

// magic glows around the matter that is about to become a golem.
func (v *view) magic(w *core.World) {
	const size = core.TileSize
	for _, p := range w.Village.People {
		if p.Goal != core.Shape || p.Work == 0 {
			continue
		}
		x, y := float32(p.Mark.X*size+size/2), float32(p.Mark.Y*size+size/2)
		done := p.Shaped()
		rl.DrawCircleLines(int32(x), int32(y), 20, rl.Fade(magic, 0.5))
		for i := range 4 { // sparks that come closer
			angle := float64(v.time)*3 + float64(i)*math.Pi/2
			far := 22 - 14*done
			rl.DrawRectangleRec(rl.Rectangle{X: x + far*float32(math.Cos(angle)) - 2, Y: y + far*float32(math.Sin(angle)) - 2, Width: 5, Height: 5}, magic)
		}
	}
}

// between is where the feet of somebody are in the middle of a step, and which one is in front.
func (v *view) between(from, at core.Place, step, long int, part float32) (x, y float32, foot int) {
	x, y = feet(at)
	if from != at && long > 0 {
		left := max(float32(step)+1-part, 0) / float32(long)
		x += float32((from.X-at.X)*core.TileSize) * left
		y += float32((from.Y-at.Y)*core.TileSize) * left
		foot = int(v.time*6) % 2
	}
	return x, y, foot
}

// raid adds the ship and the machines.
func (v *view) raid(w *core.World, part float32) {
	r := &w.Raid
	if r.Ship == nil {
		return
	}
	if !w.Overland() {
		x, y := feet(*r.Ship)
		ship := thing(bigShip, x, y+4+2*float32(math.Sin(float64(v.time)*2)), 0)
		ship.big = true
		v.add(ship)
	}
	v.beasts(w, r.Robots, part)
}

// lairs adds the homes of the enemies and who lives there.
func (v *view) lairs(w *core.World, part float32) {
	for _, l := range w.Lairs {
		v.beasts(w, l.Beasts, part)
		if !w.Village.Sees(l.At) {
			continue
		}
		x, y := feet(l.At)
		s := thing(bigDen+int(l.Kind), x, y+4, 60)
		s.big = true
		if l.Health < 100 {
			s.health = l.Health
		}
		v.add(s)
	}
}

var beastCells = [...]int{core.Machine: cellRobot, core.Orc: cellOrc, core.Wolf: cellWolf}

// beasts adds the enemies, as far as somebody can see them.
func (v *view) beasts(w *core.World, all []core.Robot, part float32) {
	for _, m := range all {
		if !w.Village.Sees(m.At) {
			continue
		}
		x, y, foot := v.between(m.From, m.At, m.Step, m.Long, part)
		s := thing(beastCells[m.Kind]+foot, x+float32(m.ID*5%11)-5, y+float32(m.ID*7%9)-6, 34)
		s.alive = true
		if full := m.Full(); m.Health < full || m.Kind == core.Machine {
			s.health = 100 * m.Health / full
		}
		if m.Ore > 0 {
			s.carries = cellOre
		} else if m.Fruit > 0 {
			s.carries = cellFruit
		}
		v.add(s)
	}
}

// coming draws rings around a ship in sight that nobody overlooks.
func (v *view) coming(w *core.World) {
	if _, coming := w.Raid.Coming(w.Tick); !coming || w.Raid.Ship == nil {
		return
	}
	x, y := feet(*w.Raid.Ship)
	for i := range 2 {
		part := float32(math.Mod(float64(v.time)*0.7+float64(i)*0.5, 1))
		ring(x, y-8, 22+30*part, 3, rl.Fade(alarm, 1-part))
	}
}

func ring(x, y, radius, thick float32, c rl.Color) {
	rl.DrawRing(rl.Vector2{X: x, Y: y}, radius-thick, radius, 0, 360, 32, c)
}

// health is a bar above a head.
func health(x, y float32, part int) {
	rl.DrawRectangleRec(rl.Rectangle{X: x + 3, Y: y - 5, Width: 26, Height: 6}, ink)
	rl.DrawRectangleRec(rl.Rectangle{X: x + 4, Y: y - 4, Width: 24 * float32(max(part, 0)) / 100, Height: 4}, gold)
}

// clouds are shadows that the wind carries over the map.
func (v *view) clouds(wind core.Wind) {
	const wide = core.Width*core.TileSize + 240
	for i := range 24 {
		speed := float32(6 + 3*i)
		if wind == core.East || wind == core.West {
			speed *= 2
		}
		x := float32(math.Mod(float64(v.time*speed)+float64(i*733), wide)) - 120
		if wind == core.West {
			x = core.Width*core.TileSize - x
		}
		y := float32((70 + i*167) % (core.Height * core.TileSize))
		if !v.shows(x, y) {
			continue
		}
		rl.DrawEllipse(int32(x), int32(y), 90, 30, rl.Fade(ink, 0.10))
		rl.DrawEllipse(int32(x)+40, int32(y)-16, 60, 26, rl.Fade(ink, 0.10))
	}
}

func (v *view) cursor(p *core.Play, dt float32) {
	middle := func(p core.Place) (x, y float32) {
		return (float32(p.X) + 0.5) * core.TileSize, (float32(p.Y) + 0.5) * core.TileSize
	}
	if v.deed != p.Deed.No {
		v.deed, v.flash = p.Deed.No, 0.35
	}
	if v.flash > 0 && v.pace.Less < 2 {
		v.flash -= dt
		x, y := middle(p.Deed.At)
		ring(x, y, 18+(0.35-v.flash)*90, 4, rl.Fade(gold, max(v.flash/0.35, 0)))
	}
	x, y := middle(p.Cursor)
	ring(x, y, 21, 6, ink)
	ring(x, y, 20, 3, ivory)
}

// bar shows both hands with what they hold and says what is at the cursor.
func (v *view) bar(g *core.Game) {
	p := g.Play
	rl.DrawRectangle(0, core.StripTop, core.ScreenWidth, core.ScreenHeight-core.StripTop, ink)
	left, color := p.Describe(), ivory
	if g.SaveFailed {
		left, color = "Speichern geht nicht", gold
	} else if p.Message != "" {
		left, color = p.Message, gold
	}
	text(left, 10, core.StripTop+3, small, color)

	color = faint
	notes := []string{p.World.Village.Summary()}
	if seconds, coming := p.World.Raid.Coming(p.World.Tick); coming {
		notes, color = append(notes, "Angriff "+strconv.Itoa(seconds)+" s"), alarm
	} else if wind := p.World.Wind.String(); wind != "" {
		notes = append(notes, wind)
	}
	if p.Speed > 1 {
		notes = append(notes, strconv.Itoa(p.Speed)+"x")
	}
	slices.Reverse(notes)
	room := core.ScreenWidth - 40 - rl.MeasureText(left, small)
	for len(notes) > 1 && rl.MeasureText(strings.Join(notes, ", "), small) > room {
		notes = notes[:len(notes)-1] // the numbers of the village come back after the message
	}
	right := strings.Join(notes, ", ")
	text(right, core.ScreenWidth-10-rl.MeasureText(right, small), core.StripTop+3, small, color)

	v.hand(core.ForceArea, "Kraft", p.Force.String(), forceCells[p.Force], "L1")
	v.hand(core.MatterArea, "Stoff", p.Matter.String(), matterCells[p.Matter], "R1")
	v.next(core.NextForceArea, forceCells[p.Force.Next()], "L2")
	v.next(core.NextMatterArea, matterCells[p.Matter.Next()], "R2")
	a := core.PauseArea
	plate(a, panel)
	rl.DrawRectangleLinesEx(rl.Rectangle{X: float32(a.X + 2), Y: float32(a.Y + 2), Width: float32(a.W - 4), Height: float32(a.H - 4)}, 2, gold)
	if showsKeys {
		centered("Pause", a.X+a.W/2, a.Y+12, small, ivory)
		padKey("Start", float32(a.X+a.W/2), float32(a.Y+50))
	} else {
		rl.DrawRectangle(a.X+a.W/2-11, a.Y+12, 8, 24, gold)
		rl.DrawRectangle(a.X+a.W/2+3, a.Y+12, 8, 24, gold)
		centered("Pause", a.X+a.W/2, a.Y+44, small, ivory)
	}
}

func (v *view) hand(a core.Rect, title, name string, cell int, key string) {
	plate(a, lit)
	v.tiles.draw(cell, float32(a.X+10), float32(a.Y+12), 48, rl.White)
	text(title, a.X+68, a.Y+12, small, faint)
	text(name, a.X+68, a.Y+34, large, ivory)
	if showsKeys {
		padKey(key, float32(a.X+a.W-28), float32(a.Y+20))
	}
}

// next shows small what the hand would hold after a press.
func (v *view) next(a core.Rect, cell int, key string) {
	plate(a, panel)
	x, y := float32(a.X+a.W/2), float32(a.Y+a.H/2)
	if showsKeys {
		padKey(key, x, y-16)
		v.tiles.draw(cell, x-16, y, 32, rl.White)
		return
	}
	v.tiles.draw(cell, x-30, y-16, 32, rl.White)
	rl.DrawTriangle(rl.Vector2{X: x + 12, Y: y - 10}, rl.Vector2{X: x + 12, Y: y + 10}, rl.Vector2{X: x + 26, Y: y}, faint)
}

func (v *view) heading(g *core.Game) {
	const middle = core.ScreenWidth / 2
	switch g.Screen {
	case core.TitleScreen:
		centered(g.Heading(), middle, 36, huge, gold)
		for i, line := range wrap(core.Motto, small, 540) {
			centered(line, middle, int32(108+i*26), small, ivory)
		}
		version := "v" + core.Version
		text(version, core.ScreenWidth-10-rl.MeasureText(version, small), core.ScreenHeight-26, small, faint)
		if g.SaveFailed {
			text("Speichern geht nicht", 10, core.ScreenHeight-26, small, gold)
		}
	case core.SureScreen:
		centered(g.Heading(), middle, 90, huge, gold)
		centered("Die alte Welt geht dabei verloren.", middle, 180, small, ivory)
	case core.ControlsScreen:
		centered(g.Heading(), middle, 16, large, gold)
		y := int32(56)
		for _, c := range controls {
			if onlyTouch() && c.touch == "" || showsKeys && c.touch == "Karte ziehen" {
				continue
			}
			if showsKeys {
				for j, key := range c.pad {
					padKey(key, float32(110+j*76), float32(y+12))
				}
				if len(c.pad) == 0 {
					text("Steuerkreuz", 78, y+2, small, faint)
				}
			} else if onlyTouch() {
				text(c.touch, 60, y+2, small, faint)
			} else {
				text(c.keyboard, 60, y+2, small, faint)
			}
			text(c.does, 250, y+2, small, ivory)
			y += 37
		}
	case core.GuideScreen:
		v.guide(g)
	case core.PauseScreen:
		centered(g.Heading(), middle, 30, huge, gold)
		for i, line := range g.Play.World.Progress() {
			centered(line, middle, int32(110+i*30), small, ivory)
		}
	case core.GoalScreen:
		centered(g.Heading(), middle, 30, huge, gold)
		for i, line := range core.GoalLines {
			centered(line, middle, int32(112+i*33), small, ivory)
		}
	case core.EndScreen:
		centered(g.Heading(), middle, 40, huge, gold)
		story, numbers := g.Ending()
		lines := wrap(story, small, 560)
		for i, line := range lines {
			centered(line, middle, int32(116+i*28), small, ivory)
		}
		centered(numbers, middle, int32(126+len(lines)*28), small, faint)
	}
}

// control explains one button, with its name on the handheld, on a keyboard and for a finger.
type control struct {
	pad             []string
	keyboard, touch string
	does            string
}

var controls = []control{
	{nil, "Pfeile, Maus", "Karte tippen", "Hand bewegen"},
	{nil, "Maus ziehen", "Karte ziehen", "Karte verschieben"},
	{[]string{"L1"}, "Q", "Feld Kraft", "Kraft der linken Hand wirken"},
	{[]string{"R1"}, "E", "Feld Stoff", "Stoff der rechten Hand legen"},
	{[]string{"L2", "R2"}, "1 und 2", "Ganz außen", "Andere Kraft, anderer Stoff"},
	{[]string{"A", "B"}, "Enter, Esc", "", "Bestätigen, zurück"},
	{[]string{"X"}, "Tab", "Zeichen am Rand", "Zu Wunsch, Feind oder Lager"},
	{[]string{"Y"}, "M", "Pausenmenü", "Weltkarte"},
	{[]string{"Start"}, "P", "Mitte unten", "Pause"},
	{[]string{"Select"}, "T", "Pausenmenü", "Tempo der Zeit"},
}

func (v *view) menu(m *core.Menu) {
	for i, b := range m.Buttons {
		back, letters := panel, ivory
		if b.Renewable() {
			letters = gold
		}
		if i == m.Selected {
			back = lit
		}
		plate(b.Area, back)
		if i == m.Selected {
			edge := rl.Rectangle{X: float32(b.Area.X), Y: float32(b.Area.Y), Width: float32(b.Area.W), Height: float32(b.Area.H)}
			rl.DrawRectangleLinesEx(edge, 3, gold)
			padKey("A", float32(b.Area.X+b.Area.W-24), float32(b.Area.Y+b.Area.H/2))
		}
		size := int32(large)
		if rl.MeasureText(b.Label, size) > b.Area.W-60 {
			size = small
		}
		centered(b.Label, b.Area.X+b.Area.W/2, b.Area.Y+(b.Area.H-size)/2, size, letters)
	}
}

func plate(a core.Rect, c rl.Color) {
	rl.DrawRectangle(a.X+2, a.Y+2, a.W-4, a.H-4, c)
}

func text(s string, x, y, size int32, c rl.Color) { rl.DrawText(s, x, y, size, c) }

func centered(s string, x, y, size int32, c rl.Color) {
	text(s, x-rl.MeasureText(s, size)/2, y, size, c)
}

// shadeOf is how dark the world behind a menu gets. The guide has much to read.
func shadeOf(s core.Screen) float32 {
	if s == core.GuideScreen {
		return 0.88
	}
	return 0.72
}
