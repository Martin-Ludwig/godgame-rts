package core

import "strconv"

// The guide is a book to page through: how the world works and what can be combined.
// guide_test.go plays every combination, so nothing in it is only claimed.

// Icon is a picture on a page. The layer that draws knows what each looks like.
type Icon uint8

const (
	NoIcon Icon = iota
	WaterIcon
	EarthIcon
	FireIcon
	AirIcon
	SeedIcon
	SoilIcon
	StoneIcon
	OreIcon
	SeaIcon
	SandIcon
	MeadowIcon
	RockIcon
	PondIcon
	SproutIcon
	TreeIcon
	FruitIcon
	CloudIcon
	StormIcon
	CampIcon
	HutIcon
	StatueIcon
	PersonIcon
	StoneGolemIcon
	OreGolemIcon
	MachineIcon
	WolfIcon
	OrcIcon
	DenIcon
	FortressIcon
	MistIcon
	WishIcon
	HeartIcon
	FearIcon
	RuinIcon
	Icons
)

// Page is one page of the guide. Of a combination, the first two icons make the third.
type Page struct {
	Title string
	Combo bool
	Icons []Icon
	Text  string
}

// Page is the one that is open.
func (g *Game) Page() Page { return Guide[g.page] }

// PageNumber says where in the book it is.
func (g *Game) PageNumber() string {
	chapter := textBasics
	if g.Page().Combo {
		chapter = textCombo
	}
	return chapter + ", " + strconv.Itoa(g.page+1) + textOf + strconv.Itoa(len(Guide))
}

// The three buttons below a page.
const (
	pageBack = iota
	pageClose
	pageNext
)

func (g *Game) openGuide() {
	back := g.openTitle
	if g.Screen == PauseScreen {
		back = g.openPause
	}
	if g.Play != nil {
		g.Play.read = true
	}
	turn := func(by int) func() {
		return func() { g.page = (g.page + by + len(Guide)) % len(Guide) }
	}
	const wide, top = 204, ScreenHeight - 12 - buttonHeight
	area := func(i int32) Rect { return Rect{8 + i*(wide+buttonGap), top, wide, buttonHeight} }
	g.show(GuideScreen, &Menu{Selected: pageNext, back: back, Buttons: []Button{
		pageBack:  {Label: textBack, Area: area(0), do: turn(-1)},
		pageClose: {Label: textClose, Area: area(1), do: back},
		pageNext:  {Label: textResume, Area: area(2), do: turn(1)},
	}})
}

// leaf turns the pages with the buttons of the hands.
func (g *Game) leaf(in Input) bool {
	switch {
	case in.Force:
		g.Menu.Buttons[pageBack].do()
	case in.Matter:
		g.Menu.Buttons[pageNext].do()
	default:
		return false
	}
	return true
}
