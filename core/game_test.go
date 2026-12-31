package core

import (
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

type memory struct {
	data, aside []byte
	err         error
}

func (m *memory) Load() ([]byte, error)   { return m.data, m.err }
func (m *memory) Save(data []byte) error  { m.data = data; return m.err }
func (m *memory) Aside(data []byte) error { m.aside = data; return nil }

const frame = time.Second / 60

func open(m *memory) *Game {
	return NewGame(Options{CanQuit: true, Store: m, Seed: func() uint64 { return 3 }})
}

// begin starts a new world from the title and reads what the goal is.
func begin(g *Game) {
	g.Update(Input{Confirm: true}, frame)
	g.Update(Input{Down: true}, frame) // without the lessons
	g.Update(Input{Confirm: true}, frame)
}

func labels(g *Game) string {
	var all []string
	for _, b := range g.Menu.Buttons {
		all = append(all, b.Label)
	}
	return strings.Join(all, ",")
}

func center(r Rect) *Point { return &Point{r.X + r.W/2, r.Y + r.H/2} }

func TestCoreStaysFreeOfTheWindow(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	for _, name := range files {
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range file.Imports {
			if strings.Contains(i.Path.Value, "raylib") || strings.Contains(i.Path.Value, "syscall/js") {
				t.Errorf("%s imports %s", name, i.Path.Value)
			}
		}
	}
}

func TestVersionIsSemVer(t *testing.T) {
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(Version) {
		t.Errorf("version %q", Version)
	}
}

func TestOnlyButtonsFromTitleToWorldAndBack(t *testing.T) {
	m := &memory{}
	g := open(m)
	begin(g)
	if g.Screen != PlayScreen {
		t.Fatalf("A on the title leads to screen %d", g.Screen)
	}
	g.Update(Input{Confirm: true}, frame) // the seed the first message asks for
	if p := g.Play.World.At(g.Play.Cursor).Plant; p != SeedPlant {
		t.Errorf("A lays down plant %d: %s", p, g.Play.Message)
	}
	g.Update(Input{Pause: true}, frame)
	if g.Screen != PauseScreen {
		t.Fatal("Start does not pause")
	}
	before := g.Play.World.Tick
	for range 60 {
		g.Update(Input{}, frame)
	}
	if g.Play.World.Tick != before {
		t.Error("the world goes on during the pause")
	}
	g.Update(Input{Right: true}, frame)
	g.Update(Input{Confirm: true}, frame) // the pace
	if g.Play.Speed != 2 || g.Screen != PauseScreen {
		t.Errorf("speed %d on screen %d", g.Play.Speed, g.Screen)
	}
	g.Update(Input{Down: true}, frame)
	g.Update(Input{Down: true}, frame)
	g.Update(Input{Confirm: true}, frame)
	if want := "Weiterspielen,Neue Welt,Steuerung,Handbuch,Beenden"; g.Screen != TitleScreen || labels(g) != want {
		t.Errorf("screen %d with %s, want the title with %s", g.Screen, labels(g), want)
	}
}

func TestReload(t *testing.T) {
	m := &memory{}
	g := open(m)
	begin(g)
	g.Update(Input{NextForce: true, NextMatter: true, Right: true}, frame)
	for range 300 {
		g.Update(Input{Force: true}, frame)
	}
	g.Save()
	again := open(m)
	if !reflect.DeepEqual(again.Play.World, g.Play.World) || again.Play.Cursor != g.Play.Cursor || again.Play.Force != Earth || again.Play.Matter != Soil {
		t.Error("the loaded game differs")
	}
	for range 100 {
		again.Play.World.Step()
		g.Play.World.Step()
	}
	if !reflect.DeepEqual(again.Play.World, g.Play.World) {
		t.Error("the loaded world goes on differently")
	}
}

func TestNewWorldAsksFirst(t *testing.T) {
	m := &memory{}
	g := open(m)
	begin(g)
	g.Update(Input{Confirm: true}, frame)
	g.Save()
	g = open(m)
	saved := string(m.data)
	g.Update(Input{Tap: center(g.Menu.Buttons[1].Area)}, frame)
	if g.Screen != SureScreen || string(m.data) != saved {
		t.Fatal("the old world is gone without a question")
	}
	g.Update(Input{Back: true}, frame)
	if g.Screen != TitleScreen {
		t.Error("B does not go back")
	}
}

func TestUnreadableSaveIsKept(t *testing.T) {
	for _, data := range []string{"no json", `{"format":3,"world":{"raid":{"robots":[{"at":{"X":99}}]}}}`, `{"format":99}`, `{"format":1}`, `{"format":1,"world":{"tiles":[{"g":9}]}}`} {
		m := &memory{data: []byte(data)}
		if g := open(m); g.Play != nil || string(m.aside) != data {
			t.Errorf("%s: play %v, aside %q", data, g.Play, m.aside)
		}
	}
}

// A store that cannot be read must not lead to a new world over the old one unnoticed.
func TestSaveFailureIsShown(t *testing.T) {
	if g := open(&memory{err: errors.New("blocked")}); !g.SaveFailed {
		t.Error("nobody hears about it")
	}
}

func TestUpdateButton(t *testing.T) {
	m, ready, renewed := &memory{}, false, 0
	g := NewGame(Options{Store: m, Seed: func() uint64 { return 1 }, Newer: func() bool { return ready }, Renew: func() { renewed++ }})
	begin(g)
	ready = true
	for range 100 {
		g.Update(Input{}, frame)
	}
	if g.Screen != PlayScreen || renewed != 0 {
		t.Fatal("an update interrupts the game")
	}
	g.openTitle()
	m.data = nil
	g.Update(Input{}, frame)
	last := g.Menu.Buttons[len(g.Menu.Buttons)-1]
	if last.Label != "Update" {
		t.Fatalf("the title shows %s", labels(g))
	}
	g.Update(Input{Tap: center(last.Area)}, frame)
	if renewed != 1 || m.data == nil {
		t.Errorf("renewed %d times, saved %v", renewed, m.data != nil)
	}
}

func TestUpdateButtonAppearsOnTheOpenTitle(t *testing.T) {
	ready := false
	g := NewGame(Options{Store: &memory{}, Newer: func() bool { return ready }, Renew: func() {}})
	g.Update(Input{Down: true}, frame)
	ready = true
	g.Update(Input{}, frame)
	if labels(g) != "Neue Welt,Steuerung,Handbuch,Update" || g.Menu.Selected != 1 {
		t.Errorf("%s, selected %d", labels(g), g.Menu.Selected)
	}
}

// Whatever a menu shows has to be large enough for a finger, on the screen, and
// reachable with the arrows.
func TestMenus(t *testing.T) {
	for n := 1; n <= 6; n++ {
		m := newMenu(menuBottom, nil, make([]Button, n)...)
		for i, b := range m.Buttons {
			a := b.Area
			if a.H < 72 || a.X < 0 || a.Y < 160 || a.X+a.W > ScreenWidth || a.Y+a.H > ScreenHeight {
				t.Errorf("%d buttons: %d lies at %v", n, i, a)
			}
		}
		seen := map[int]bool{0: true}
		for open := []int{0}; len(open) > 0; open = open[1:] {
			for _, way := range around {
				m.Selected = open[0]
				if m.move(way); !seen[m.Selected] {
					seen[m.Selected] = true
					open = append(open, m.Selected)
				}
			}
		}
		if len(seen) != n {
			t.Errorf("%d buttons: only %d can be reached", n, len(seen))
		}
	}
}

func TestTouch(t *testing.T) {
	g := open(&memory{})
	begin(g)
	at := Point{5*TileSize + 3, 7*TileSize + 30}
	g.Update(Input{Tap: &at, Touch: &at}, frame)
	g.Update(Input{}, frame) // it counts when the finger is lifted
	if g.Play.Cursor != g.Play.World.Village.Home.plus(Place{5 - 10, 7 - 6}) || g.Play.Deed.No != 0 {
		t.Errorf("a tap on the map: cursor %v, %d deeds", g.Play.Cursor, g.Play.Deed.No)
	}
	for _, a := range []Rect{NextForceArea, ForceArea, PauseArea, GuideArea, MatterArea, NextMatterArea} {
		if a.H < 72 || a.W < 72 || a.X+a.W > ScreenWidth || a.Y+a.H > ScreenHeight {
			t.Errorf("button at %v", a)
		}
	}
	g.Update(Input{Tap: center(NextForceArea)}, frame)
	g.Update(Input{Tap: center(ForceArea)}, frame)
	g.Update(Input{Tap: center(MatterArea)}, frame)
	if g.Play.Force != Earth || g.Play.Deed.No != 2 || !g.Play.Deed.Matter {
		t.Errorf("force %v, deed %+v", g.Play.Force, g.Play.Deed)
	}
	g.Update(Input{Tap: center(PauseArea)}, frame)
	if g.Screen != PauseScreen {
		t.Error("the pause button does nothing")
	}
}

func TestHeldDirection(t *testing.T) {
	g := open(&memory{})
	begin(g)
	from := g.Play.Cursor.X
	g.Update(Input{Right: true, Held: Pad{Right: true}}, frame)
	if x := g.Play.Cursor.X; x != from+1 {
		t.Errorf("one press moves to %d", x)
	}
	for range 120 {
		g.Update(Input{Held: Pad{Right: true}}, frame)
	}
	if x := g.Play.Cursor.X; x < from+20 {
		t.Errorf("after two seconds at %d", x)
	}
}

func TestPace(t *testing.T) {
	run := func(cost func(less int) time.Duration) int {
		var p Pace
		for range 2000 {
			p.Tick(cost(p.Less))
		}
		return p.Less
	}
	if l := run(func(int) time.Duration { return frame }); l != 0 {
		t.Errorf("a fast device loses %d effects", l)
	}
	if l := run(func(less int) time.Duration { return time.Duration(50-less*15) * time.Millisecond }); l != 2 {
		t.Errorf("a slow device loses %d effects", l)
	}
	if l := run(func(int) time.Duration { return time.Second / 30 }); l != 0 {
		t.Errorf("effects are gone (%d) although it does not help", l)
	}
}

// Whoever played 0.1 keeps the island and finds people on it.
func TestOldSave(t *testing.T) {
	var old [islandWidth * islandHeight]Tile
	for i := range old {
		if x, y := i%islandWidth, i/islandWidth; x > 2 && x < 17 && y > 1 && y < 10 {
			old[i] = Tile{Ground: Meadow + Ground(i%7/6), Wet: 40}
		}
	}
	tiles, _ := json.Marshal(old)
	m := &memory{data: []byte(`{"format":1,"world":{"seed":4,"tick":900,"wind":0,"windLeft":0,"tiles":` + string(tiles) + `},"cursor":{"X":2,"Y":3},"force":1,"matter":2}`)}
	g := open(m)
	if g.Play == nil {
		t.Fatal("the old world is lost")
	}
	if g.Play.World.Tick != 900 || g.Play.Force != Earth || len(g.Play.World.Village.People) != settlers {
		t.Errorf("tick %d, %d people", g.Play.World.Tick, len(g.Play.World.Village.People))
	}
	different := 0
	for i, tile := range old {
		if now := g.Play.World.At(Place{i%islandWidth + 20, i/islandWidth + 12}); now.Ground != tile.Ground && tile.Ground != Sea {
			different++
		}
	}
	if different > 1 { // the place of the camp
		t.Errorf("another island: %d tiles", different)
	}
	if g.Play.Cursor != (Place{22, 15}) {
		t.Errorf("the hand is at %v", g.Play.Cursor)
	}
}

func TestPaceOfTime(t *testing.T) {
	g := open(&memory{})
	begin(g)
	ticks := func() int {
		before := g.Play.World.Tick
		for range 60 {
			g.Update(Input{}, frame)
		}
		return g.Play.World.Tick - before
	}
	for _, want := range []int{10, 20, 40, 10} {
		if n := ticks(); n < want-1 || n > want+4 {
			t.Errorf("%d ticks in a second at speed %d", n, g.Play.Speed)
		}
		g.Update(Input{Faster: true}, frame)
	}
	if g.Play.Speed != 2 {
		t.Fatal(g.Play.Speed)
	}
	g.Play.World.Raid.Lands = g.Play.World.Tick + shipSight
	g.Update(Input{}, 200*time.Millisecond)
	if g.Play.Speed != 1 {
		t.Error("a ship comes and the time still runs fast")
	}
}

func TestEndings(t *testing.T) {
	for _, c := range []struct {
		change  func(w *World)
		heading string
		labels  string
	}{
		{func(w *World) { w.Raid.Broken = machines }, "Sieg", "Weiter zuschauen,Neue Welt,Hauptmenü"},
		{func(w *World) { w.Raid.Trust = peaceTrust }, "Frieden", "Weiter zuschauen,Neue Welt,Hauptmenü"},
		{func(w *World) { w.Village.People = nil }, "Verloren", "Neue Welt,Hauptmenü"},
	} {
		m := &memory{}
		g := open(m)
		begin(g)
		c.change(g.Play.World)
		ship := Place{0, 0}
		g.Play.World.At(ship).Ground = Sea
		g.Play.World.Raid.Ship, g.Play.World.Raid.Landed = &ship, true
		g.Update(Input{}, 200*time.Millisecond)
		if g.Screen != EndScreen || g.Heading() != c.heading || labels(g) != c.labels {
			t.Fatalf("screen %d, %s, %s", g.Screen, g.Heading(), labels(g))
		}
		g = open(m) // it is still over after a restart
		g.Update(Input{Confirm: true}, frame)
		if lost := c.heading == "Verloren"; lost != (g.Screen == EndScreen) || !lost && g.Screen != PlayScreen {
			t.Errorf("%s: after a restart screen %d", c.heading, g.Screen)
		}
		if g.Screen == PlayScreen {
			g.Play.World.Raid.Lands = 0
			g.Update(Input{}, 200*time.Millisecond)
			if g.Screen != PlayScreen || g.Play.World.Raid.Ship != nil {
				t.Errorf("%s: the ships go on", c.heading)
			}
		}
	}
}
