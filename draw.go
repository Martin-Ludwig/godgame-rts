package main

import (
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
	pace  core.Pace
	time  float32     // seconds, for everything that moves
	other *core.World // behind the title while there is no world yet

	deed  int // the last one that was shown
	flash float32
}

func newView() *view { return &view{other: core.NewWorld(7)} }

func (v *view) draw(g *core.Game, dt time.Duration) {
	v.time += float32(dt.Seconds())
	rl.ClearBackground(ink)
	if g.Menu == nil {
		v.pace.Tick(dt)
		v.world(g.Play.World, g.Play.Part())
		v.cursor(g.Play, float32(dt.Seconds()))
		v.bar(g)
		return
	}
	world := v.other
	if g.Play != nil {
		world = g.Play.World
	}
	v.world(world, 0)
	rl.DrawRectangle(0, 0, core.ScreenWidth, core.ScreenHeight, rl.Fade(ink, 0.72))
	v.heading(g)
	v.menu(g.Menu)
}

// world draws the map. Part of the current tick has passed.
func (v *view) world(w *core.World, part float32) {
	for y := range core.Height {
		for x := range core.Width {
			v.tile(w, core.Place{X: x, Y: y})
		}
	}
	home := w.Village.Home
	v.tiles.draw(cellCamp, float32(home.X*core.TileSize), float32(home.Y*core.TileSize), core.TileSize, rl.White)
	v.golems(w, part)
	v.people(w, part)
	v.raid(w, part)
	if v.pace.Less < 1 {
		v.clouds(w.Wind)
	}
}

func (v *view) tile(w *core.World, p core.Place) {
	const size = core.TileSize
	t, x, y := w.At(p), float32(p.X*size), float32(p.Y*size)
	step := 0
	if v.pace.Less < 2 {
		step = int(v.time*2+float32(p.X*3+p.Y*5)*0.37) % 2
	}
	switch t.Ground {
	case core.Sea:
		v.tiles.draw(cellSea+step, x, y, size, rl.White)
	case core.Sand:
		v.tiles.draw(cellSand, x, y, size, rl.White)
	case core.Meadow:
		if t.Damp() {
			v.tiles.draw(cellMeadow, x, y, size, rl.White)
		} else {
			v.tiles.draw(cellDry, x, y, size, rl.White)
		}
	case core.Rock:
		v.tiles.draw(cellRock, x, y, size, rl.White)
	}
	if t.Ground != core.Sea && t.Wet > 45 { // the wetter, the darker
		rl.DrawRectangleRec(rl.Rectangle{X: x, Y: y, Width: size, Height: size}, rl.Color{R: 20, G: 60, B: 130, A: uint8(t.Wet - 45)})
	}
	if t.Puddle() && t.Thing == core.NoThing {
		v.tiles.draw(cellPuddle, x, y, size, rl.White)
	}
	if t.Plant != core.NoPlant {
		v.tiles.draw(cellSeed+int(t.Plant-core.SeedPlant), x, y, size, rl.White)
	}
	if t.Thing != core.NoThing {
		v.tiles.draw(thingCells[t.Thing], x, y, size, rl.White)
	}
	if t.Fruit > 0 {
		v.tiles.draw(cellFruit+min(t.Fruit, 2)-1, x, y, size, rl.White)
	}
	if !w.Village.Knows(p) { // the god sees everything, the people do not
		rl.DrawRectangleRec(rl.Rectangle{X: x, Y: y, Width: size, Height: size}, rl.Fade(ink, 0.35))
	}
	if t.Fire > 0 {
		v.tiles.draw(cellFire+int(v.time*6+float32(p.X+p.Y))%2, x, y, size, rl.White)
	}
}

// people walk smoothly between the tiles. Above them stands what they are after.
func (v *view) people(w *core.World, part float32) {
	const size = core.TileSize
	for _, p := range w.Village.People {
		x, y, step := v.between(p.From, p.At, p.Step, p.Long, part)
		x += float32(p.ID*7%13) - 6 // side by side on the same tile
		y += float32(p.ID*5%9) - 6
		if p.Child() {
			v.tiles.draw(cellChild+step, x, y, size, rl.White)
		} else {
			v.tiles.draw(cellPerson+step, x, y, size, rl.White)
		}
		if p.Fruit {
			v.tiles.draw(cellFruit, x+8, y+6, size/2, rl.White)
		}
		thought := -1
		switch {
		case p.Goal == core.Flee:
			thought = cellFlee
		case p.Goal == core.Drink:
			thought = cellThirst
		case p.Goal == core.Eat:
			thought = cellHunger
		case p.Goal == core.Look:
			thought = cellLook
		}
		if thought >= 0 {
			v.tiles.draw(thought, x+4, y-20, 24, rl.White)
		}
		if p.Health < 90 {
			health(x, y, p.Health)
		}
	}
}

// golems draws them and the magic around the matter that is about to become one.
func (v *view) golems(w *core.World, part float32) {
	const size = core.TileSize
	for _, g := range w.Village.Golems {
		x, y, foot := v.between(g.From, g.At, g.Step, g.Long, part)
		x += float32(g.ID*5%9) - 4
		v.tiles.draw(cellStoneGolem+2*int(g.Clay)+foot, x, y-4, size, rl.White)
		if g.Health < 100 {
			health(x, y-2, g.Health)
		}
	}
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

// between is where somebody is in the middle of a step, in pixels, and which foot is in front.
func (v *view) between(from, at core.Place, step, long int, part float32) (x, y float32, foot int) {
	x, y = float32(at.X), float32(at.Y)
	if from != at && long > 0 {
		left := max(float32(step)+1-part, 0) / float32(long)
		x += float32(from.X-at.X) * left
		y += float32(from.Y-at.Y) * left
		foot = int(v.time*6) % 2
	}
	return x * core.TileSize, y * core.TileSize, foot
}

// raid draws the ship and the machines.
func (v *view) raid(w *core.World, part float32) {
	const size = core.TileSize
	r := &w.Raid
	if r.Ship == nil {
		return
	}
	x, y := float32(r.Ship.X*size), float32(r.Ship.Y*size)
	if _, coming := r.Coming(w.Tick); coming { // a frame that nobody overlooks
		rl.DrawRectangleLinesEx(rl.Rectangle{X: x - 4, Y: y - 4, Width: size + 8, Height: size + 8}, 3, rl.Fade(alarm, 0.5+0.5*float32(math.Sin(float64(v.time)*5))))
	}
	v.tiles.draw(cellShip, x, y, size, rl.White)
	for _, m := range r.Robots {
		x, y, foot := v.between(m.From, m.At, m.Step, m.Long, part)
		x += float32(m.ID*5%11) - 5
		y += float32(m.ID*7%9) - 6
		v.tiles.draw(cellRobot+foot, x, y, size, rl.White)
		if m.Ore > 0 {
			v.tiles.draw(cellOre, x+10, y+8, size/2, rl.White)
		} else if m.Fruit > 0 {
			v.tiles.draw(cellFruit, x+10, y+8, size/2, rl.White)
		}
		health(x, y, m.Health)
	}
}

// health is a bar above a head.
func health(x, y float32, part int) {
	rl.DrawRectangleRec(rl.Rectangle{X: x + 3, Y: y - 5, Width: 26, Height: 6}, ink)
	rl.DrawRectangleRec(rl.Rectangle{X: x + 4, Y: y - 4, Width: 24 * float32(max(part, 0)) / 100, Height: 4}, gold)
}

// clouds are shadows that the wind carries over the map.
func (v *view) clouds(wind core.Wind) {
	const wide = core.Width*core.TileSize + 240
	for i := range 3 {
		speed := float32(6 + 3*i)
		if wind == core.East || wind == core.West {
			speed *= 2
		}
		x := float32(math.Mod(float64(v.time*speed)+float64(i*290), wide)) - 120
		if wind == core.West {
			x = core.Width*core.TileSize - x
		}
		y := float32(70 + i*120)
		rl.DrawEllipse(int32(x), int32(y), 90, 30, rl.Fade(ink, 0.10))
		rl.DrawEllipse(int32(x)+40, int32(y)-16, 60, 26, rl.Fade(ink, 0.10))
	}
}

func (v *view) cursor(p *core.Play, dt float32) {
	const size = core.TileSize
	x, y := float32(p.Cursor.X*size), float32(p.Cursor.Y*size)
	if v.deed != p.Deed.No {
		v.deed, v.flash = p.Deed.No, 0.35
	}
	if v.flash > 0 && v.pace.Less < 2 {
		v.flash -= dt
		grow := (0.35 - v.flash) * 90
		at := rl.Rectangle{X: float32(p.Deed.At.X*size) - grow, Y: float32(p.Deed.At.Y*size) - grow, Width: size + 2*grow, Height: size + 2*grow}
		rl.DrawRectangleLinesEx(at, 3, rl.Fade(gold, max(v.flash/0.35, 0)))
	}
	rl.DrawRectangleLinesEx(rl.Rectangle{X: x - 3, Y: y - 3, Width: size + 6, Height: size + 6}, 5, ink)
	rl.DrawRectangleLinesEx(rl.Rectangle{X: x - 2, Y: y - 2, Width: size + 4, Height: size + 4}, 3, ivory)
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
		notes, color = append(notes, "Schiff "+strconv.Itoa(seconds)+" s"), alarm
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
			if onlyTouch() && c.touch == "" {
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
	default:
		centered(g.Heading(), middle, 70, huge, gold)
	}
}

// control explains one button, with its name on the handheld, on a keyboard and for a finger.
type control struct {
	pad             []string
	keyboard, touch string
	does            string
}

var controls = []control{
	{nil, "Pfeile, Tippen", "Karte", "Hand über die Karte bewegen"},
	{[]string{"L1"}, "Q", "Feld Kraft", "Kraft der linken Hand wirken"},
	{[]string{"R1"}, "E", "Feld Stoff", "Stoff der rechten Hand legen"},
	{[]string{"L2", "X"}, "1", "Ganz links", "Andere Kraft"},
	{[]string{"R2", "Y"}, "2", "Ganz rechts", "Anderer Stoff"},
	{[]string{"A"}, "Enter", "", "Bestätigen, letzte Hand noch einmal"},
	{[]string{"B"}, "Esc", "", "Zurück"},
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
