package core

import (
	"strconv"
	"time"
)

// Options are what a device brings along.
type Options struct {
	CanQuit bool // a page in the browser cannot
	Store   Store
	Seed    func() uint64 // for a new world
	Newer   func() bool   // whether a newer version is ready, nil where there is no such thing
	Renew   func()        // starts it
}

// Screen is what is shown now.
type Screen int

const (
	TitleScreen Screen = iota
	PlayScreen
	PauseScreen
	SureScreen     // asks before a new world replaces the old one
	ControlsScreen // explains the buttons
	GoalScreen     // before a new world
	EndScreen      // the story is over
	AtlasScreen    // the whole world
	GuideScreen    // a page of the book with all combinations
	IndexScreen    // all pages at once
)

// Play is the world and what the player holds.
type Play struct {
	World  *World
	Cursor Place
	View   Point // the upper left corner of the screen on the map, in pixels
	Force  Force
	Matter Matter

	Speed   int           // 1, 2 or 4 times as fast
	Message string        // what the last deed did
	Fresh   time.Duration // it is shown for so long

	Deed    Deed // the last one, for the picture
	repeat  repeater
	drag    drag
	jumped  int
	lesson  int // 0 without one
	learn   learning
	read    bool          // the guide was open
	rest    time.Duration // less than a tick
	unsaved time.Duration
	lead    bool // the right hand acted last
}

// Deed is what a hand did. No counts up so that the picture notices a new one.
type Deed struct {
	No     int
	At     Place
	Matter bool
	Force  Force  // unless it was matter
	Stuff  Matter // if it was
}

// Game is everything. The layer that draws only reads it.
type Game struct {
	Screen Screen
	Menu   *Menu // nil while playing
	Play   *Play // nil until there is a world

	SaveFailed bool // the last try to save

	options  Options
	page     int    // of the guide
	bookmark func() // where the guide was opened
	done     bool
}

const (
	messageTime = 2500 * time.Millisecond
	saveEvery   = 10 * time.Second
	menuBottom  = 440
	tick        = time.Second / TicksPerSecond
)

// NewGame loads the saved world, if there is one, and shows the title.
func NewGame(o Options) *Game {
	g := &Game{options: o}
	data, err := o.Store.Load()
	switch {
	case err != nil:
		g.SaveFailed = true
	case data != nil:
		if g.Play, err = decode(data); err != nil {
			_ = o.Store.Aside(data) // nothing more can be done for it
			g.Play = nil
		}
	}
	g.openTitle()
	return g
}

// Done reports whether the player wants to leave.
func (g *Game) Done() bool { return g.done }

// Update lets time pass and does what the player wants.
func (g *Game) Update(in Input, dt time.Duration) {
	dt = min(max(dt, 0), 250*time.Millisecond) // after a long pause the world does not catch up
	if g.Screen == TitleScreen {
		g.offerUpdate()
	}
	if g.Screen == AtlasScreen && (in.Atlas || in.Tap != nil && AtlasArea.Contains(*in.Tap)) {
		if in.Tap != nil {
			g.Play.Cursor = Place{int(in.Tap.X-AtlasArea.X) / AtlasSize, int(in.Tap.Y-AtlasArea.Y) / AtlasSize}
			g.Play.center(g.Play.Cursor)
		}
		g.resume()
		return
	}
	if g.Screen == GuideScreen && g.leaf(in) {
		return
	}
	if g.Menu != nil {
		if in.Pause && g.Screen == PauseScreen {
			g.resume()
			return
		}
		g.Menu.update(in)
		return
	}
	if in.Guide || in.Tap != nil && GuideArea.Contains(*in.Tap) {
		g.openGuide()
		return
	}
	if in.Pause || in.Back || in.Tap != nil && PauseArea.Contains(*in.Tap) {
		g.openPause()
		return
	}
	if in.Atlas {
		g.openAtlas()
		return
	}
	before := g.Play.World.Outcome
	g.Play.update(in, dt)
	if g.Play.World.Outcome != before {
		g.Save()
		g.openEnd()
		return
	}
	if g.Play.unsaved += dt; g.Play.unsaved >= saveEvery {
		g.Save()
	}
}

// Save writes the world down. A device calls it too before the game may vanish.
func (g *Game) Save() {
	if g.Play == nil {
		return
	}
	g.Play.unsaved = 0
	data, err := encode(g.Play)
	if err == nil {
		err = g.options.Store.Save(data)
	}
	g.SaveFailed = err != nil
}

func (g *Game) openTitle() {
	var buttons []Button
	if g.Play != nil {
		buttons = append(buttons, Button{Label: textContinue, do: g.resume}, Button{Label: textNew, do: g.askNew})
	} else {
		buttons = append(buttons, Button{Label: textNew, do: g.start})
	}
	buttons = append(buttons, Button{Label: textControls, do: g.openControls}, Button{Label: textGuide, do: g.openGuide})
	if g.options.CanQuit {
		buttons = append(buttons, Button{Label: textQuit, do: func() { g.done = true }})
	}
	if g.newer() {
		buttons = append(buttons, Button{Label: textUpdate, do: g.renew})
	}
	g.show(TitleScreen, newMenu(menuBottom, nil, buttons...))
}

func (g *Game) newer() bool { return g.options.Newer != nil && g.options.Newer() }

// offerUpdate adds the button as soon as a version is ready.
func (g *Game) offerUpdate() {
	if g.Menu.Buttons[len(g.Menu.Buttons)-1].Label != textUpdate && g.newer() {
		selected := g.Menu.Selected
		g.openTitle()
		g.Menu.Selected = selected
	}
}

// Renewable reports whether a button starts a newer version.
func (b Button) Renewable() bool { return b.Label == textUpdate }

func (g *Game) renew() {
	g.Save()
	g.options.Renew()
}

func (g *Game) show(s Screen, m *Menu) { g.Screen, g.Menu = s, m }

func (g *Game) resume() {
	if g.Play.World.Outcome == Lost {
		g.openEnd()
		return
	}
	g.show(PlayScreen, nil)
}

// openEnd tells how the story ended. Whoever has won may go on watching.
func (g *Game) openEnd() {
	buttons := []Button{{Label: textNew, do: g.start}, {Label: textMain, do: g.openTitle}}
	if g.Play.World.Outcome != Lost {
		buttons = append([]Button{{Label: textFreePlay, do: g.resume}}, buttons...)
	}
	g.show(EndScreen, newMenu(menuBottom, nil, buttons...))
}

// Ending describes the end of the story in a sentence and in numbers.
func (g *Game) Ending() (text, numbers string) {
	w := g.Play.World
	numbers = strconv.Itoa(w.Tick/TicksPerSecond/60) + " Minuten, " + strconv.Itoa(len(w.Village.People)) + " Leute, " +
		strconv.Itoa(len(w.Village.Golems)) + " Golems"
	return endings[w.Outcome].text, numbers
}

func (g *Game) start() {
	w := NewWorld(g.options.Seed())
	g.Play = &Play{Speed: 1, World: w, Cursor: w.garden()}
	g.Play.center(w.Village.Home)
	g.Play.say(sayStart)
	g.Save()
	g.show(GoalScreen, newMenu(menuBottom, g.resume,
		Button{Label: textTeach, do: func() {
			g.Play.teach(1)
			g.resume()
		}},
		Button{Label: textBegin, do: g.resume}))
}

func (g *Game) askNew() {
	m := newMenu(menuBottom, g.openTitle, Button{Label: textBack, do: g.openTitle}, Button{Label: textReplace, do: g.start})
	g.show(SureScreen, m)
}

func (g *Game) openPause() {
	g.Save()
	teach := Button{Label: textLesson, do: func() {
		g.Play.teach(1)
		g.resume()
	}}
	if g.Play.lesson > 0 {
		teach = Button{Label: textSkip, do: func() {
			g.Play.teach(0)
			g.resume()
		}}
	}
	g.show(PauseScreen, newMenu(menuBottom+10, g.resume,
		Button{Label: textResume, do: g.resume},
		Button{Label: textPace + strconv.Itoa(g.Play.Speed) + "x", do: func() {
			g.Play.faster()
			g.openPause()
			g.Menu.Selected = 1
		}},
		Button{Label: textAtlas, do: g.openAtlas},
		Button{Label: textGuide, do: g.openGuide},
		teach,
		Button{Label: textMain, do: g.openTitle}))
}

func (g *Game) openAtlas() {
	g.show(AtlasScreen, newMenu(ScreenHeight-12, g.resume, Button{Label: textBack, do: g.resume}))
}

func (g *Game) openControls() {
	g.show(ControlsScreen, newMenu(ScreenHeight-12, g.openTitle, Button{Label: textBack, do: g.openTitle}))
}

// Heading is what stands above a menu.
func (g *Game) Heading() string {
	if g.Screen == EndScreen {
		return endings[g.Play.World.Outcome].heading
	}
	return [...]string{Title, "", textPaused, textSure, textControls, textGoal, "", textAtlas, textGuide, textGuide}[g.Screen]
}

func (p *Play) update(in Input, dt time.Duration) {
	if p.Fresh -= dt; p.Fresh <= 0 {
		p.Message, p.Fresh = "", 0
	}
	step := p.repeat.steps(in, dt)
	p.Cursor.X = min(max(p.Cursor.X+step.X, 0), Width-1)
	p.Cursor.Y = min(max(p.Cursor.Y+step.Y, 0), Height-1)
	if step != (Place{}) {
		p.follow()
	}
	p.touch(in)
	if in.Jump {
		p.jump()
	}

	pressed := func(area Rect) bool { return in.Tap != nil && area.Contains(*in.Tap) }
	if in.NextForce || pressed(NextForceArea) {
		p.Force = p.Force.Next()
	}
	if in.NextMatter || pressed(NextMatterArea) {
		p.Matter = p.Matter.Next()
	}
	force, matter := in.Force || pressed(ForceArea), in.Matter || pressed(MatterArea)
	if in.Confirm { // the hand that acted last does it again, at first the one with the seeds
		force, matter = force || p.Deed.No > 0 && !p.lead, matter || p.Deed.No == 0 || p.lead
	}
	if (force || matter) && !p.World.Village.Sees(p.Cursor) {
		p.say(sayMist)
		force, matter = false, false
	}
	if force && p.Rest() > 0 {
		p.say(p.Force.String() + sayRest)
		force = false
	}
	if force {
		p.World.Rested[p.Force] = p.World.Tick + rest[p.Force]
		p.act(false, p.World.Cast(p.Force, p.Cursor))
		p.learn.force, p.learn.at = p.Force, p.Cursor
		p.World.sign(p.Cursor, p.Force == Fire)
	}
	if matter {
		p.act(true, p.World.Put(p.Matter, p.Cursor))
		p.learn.matter, p.learn.at = p.Matter, p.Cursor
		p.World.sign(p.Cursor, false)
	}

	p.learnt()

	if in.Faster {
		p.faster()
	}
	_, before := p.World.Raid.Coming(p.World.Tick)
	for p.rest += dt * time.Duration(p.Speed); p.rest >= tick; p.rest -= tick {
		p.World.Step()
		if news := p.World.takeNews(); news != "" {
			p.say(news)
		}
	}
	if _, now := p.World.Raid.Coming(p.World.Tick); now && !before {
		p.Speed = 1 // now it gets exciting
	}
}

func (p *Play) faster() { p.Speed = map[int]int{1: 2, 2: 4, 4: 1}[p.Speed] }

// Part is how much of the current tick has passed, from 0 to 1, for smooth steps.
func (p *Play) Part() float32 { return float32(p.rest) / float32(tick) }

func (p *Play) act(matter bool, message string) {
	p.lead = matter
	p.Deed = Deed{p.Deed.No + 1, p.Cursor, matter, p.Force, p.Matter}
	p.say(message)
}

// Rest is how much of its rest the force in the hand still needs, from 1 to 0.
func (p *Play) Rest() float32 {
	return max(float32(p.World.Rested[p.Force]-p.World.Tick), 0) / float32(rest[p.Force])
}

// Marks returns what the picture has not shown yet.
func (p *Play) Marks() []Mark {
	all := p.World.marks
	p.World.marks = nil
	return all
}

func (p *Play) say(s string) { p.Message, p.Fresh = s, messageTime }

// Describe says in words what is at the cursor, so nobody has to tell colors apart.
func (p *Play) Describe() string {
	if !p.World.Village.Sees(p.Cursor) {
		return textMist
	}
	foe := ""
	p.World.foes(func(m *Robot) {
		if m.At == p.Cursor {
			foe = m.describe()
		}
	})
	if foe != "" {
		return foe
	}
	if l := p.World.lairAt(p.Cursor); l != nil {
		return l.Kind.String() + ", " + strconv.Itoa(max(l.Health, 0)) + "%"
	}
	for _, g := range p.World.Village.Golems {
		if g.At == p.Cursor {
			return g.describe()
		}
	}
	if s := p.World.Raid.Ship; s != nil && *s == p.Cursor {
		return textShip
	}
	for _, q := range p.World.Village.People {
		if q.At == p.Cursor {
			return q.describe()
		}
	}
	if wish := p.World.Village.Wish; wish != nil && wish.At == p.Cursor {
		return textWish + wish.Kind.String()
	}
	t := p.World.At(p.Cursor)
	if p.Cursor == p.World.Village.Home {
		return textHome
	}
	s := t.Ground.String()
	if t.Ground != Sea {
		switch {
		case t.Puddle():
			s += ", Pfütze"
		case t.Wet > burnWet:
			s += ", nass"
		case t.Damp():
			s += ", feucht"
		default:
			s += ", trocken"
		}
	}
	if t.Plant != NoPlant {
		s += ", " + t.Plant.String()
	}
	if t.Fruit > 0 {
		s += " mit Früchten"
	}
	if t.Thing != NoThing {
		s += ", " + t.Thing.String()
	}
	if t.Fire > 0 {
		s += ", brennt"
	}
	return s
}
