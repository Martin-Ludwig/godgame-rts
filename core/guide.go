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
	pageAll
	pageNext
)

// The overview shows every page as a tile.
const (
	indexColumns = 8
	indexTop     = 52
	indexWidth   = ScreenWidth / indexColumns
	indexHeight  = 82
)

// openGuide shows the overview. From there it goes back to where the player was.
func (g *Game) openGuide() {
	g.bookmark = g.resume
	switch g.Screen {
	case PauseScreen:
		g.bookmark = g.openPause
	case TitleScreen:
		g.bookmark = g.openTitle
	}
	if g.Play != nil {
		g.Play.read = true
	}
	g.openIndex()
}

func (g *Game) openIndex() {
	m := &Menu{Selected: g.page, back: g.bookmark}
	for i := range Guide {
		x, y := int32(i%indexColumns), int32(i/indexColumns)
		m.Buttons = append(m.Buttons, Button{Label: Guide[i].Title, Area: Rect{x * indexWidth, indexTop + y*indexHeight, indexWidth, indexHeight}, do: func() {
			g.page = i
			g.openPage()
		}})
	}
	m.Buttons = append(m.Buttons, Button{Label: textClose, Area: Rect{170, ScreenHeight - 12 - buttonHeight + 4, buttonWidth, buttonHeight}, do: g.bookmark})
	g.show(IndexScreen, m)
}

func (g *Game) openPage() {
	turn := func(by int) func() {
		return func() { g.page = (g.page + by + len(Guide)) % len(Guide) }
	}
	const wide, top = 204, ScreenHeight - 12 - buttonHeight
	area := func(i int32) Rect { return Rect{8 + i*(wide+buttonGap), top, wide, buttonHeight} }
	g.show(GuideScreen, &Menu{Selected: pageNext, back: g.openIndex, Buttons: []Button{
		pageBack: {Label: textBack, Area: area(0), do: turn(-1)},
		pageAll:  {Label: textIndex, Area: area(1), do: g.openIndex},
		pageNext: {Label: textResume, Area: area(2), do: turn(1)},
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
