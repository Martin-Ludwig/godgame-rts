package core

// Button is one line of a menu.
type Button struct {
	Label string
	Area  Rect
	do    func()
}

// Menu is a list of buttons. Up and down select, a finger presses directly.
type Menu struct {
	Buttons  []Button
	Selected int
	back     func() // nil if there is nothing to go back to
}

const (
	buttonWidth  = 300
	buttonHeight = 72
	buttonGap    = 6
)

// newMenu puts the buttons below each other, the last one ends at bottom. More than
// three stand in two columns, otherwise they would be too small for a finger.
func newMenu(bottom int32, back func(), buttons ...Button) *Menu {
	columns := 1
	if len(buttons) > 3 {
		columns = 2
	}
	rows := (len(buttons) + columns - 1) / columns
	top := bottom - int32(rows)*(buttonHeight+buttonGap) + buttonGap
	left := int32(ScreenWidth-columns*buttonWidth-(columns-1)*buttonGap) / 2
	for i := range buttons {
		column, row := int32(i%columns), int32(i/columns)
		buttons[i].Area = Rect{left + column*(buttonWidth+buttonGap), top + row*(buttonHeight+buttonGap), buttonWidth, buttonHeight}
	}
	return &Menu{Buttons: buttons, back: back}
}

func (m *Menu) update(in Input) {
	switch {
	case in.Tap != nil:
		for i, b := range m.Buttons {
			if b.Area.Contains(*in.Tap) {
				m.Selected = i
				b.do()
				return
			}
		}
	case in.Confirm:
		m.Buttons[m.Selected].do()
	case in.Back && m.back != nil:
		m.back()
	default:
		m.move(Pad{in.Up, in.Down, in.Left, in.Right}.way())
	}
}

// move selects the nearest button that lies in this direction.
func (m *Menu) move(way Place) {
	if way == (Place{}) {
		return
	}
	from, best, near := m.Buttons[m.Selected].Area, -1, int32(1<<30)
	for i, b := range m.Buttons {
		dx, dy := b.Area.X-from.X, b.Area.Y-from.Y
		along, aside := dx*int32(way.X)+dy*int32(way.Y), dx*int32(way.Y)+dy*int32(way.X)
		if along <= 0 {
			continue
		}
		if far := along + 4*max(aside, -aside); far < near {
			best, near = i, far
		}
	}
	if best >= 0 {
		m.Selected = best
	}
}
