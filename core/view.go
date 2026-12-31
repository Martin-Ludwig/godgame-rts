package core

// The screen shows a part of the world. It follows the hand, a finger pushes it, and at
// its edge signs point to what needs the god.

// drag is a finger on the map. Only when it is lifted without having moved it was a tap.
type drag struct {
	on, moved   bool
	start, last Point
}

const (
	dragFrom   = 10 // pixels until a finger pushes the map
	viewMargin = 3  // tiles between the hand and the edge
)

func (p *Play) look(x, y int32) {
	p.View = Point{min(max(x, 0), Width*TileSize-MapArea.W), min(max(y, 0), Height*TileSize-MapArea.H)}
}

func (p *Play) center(at Place) {
	p.look(int32(at.X)*TileSize-MapArea.W/2, int32(at.Y)*TileSize-MapArea.H/2)
}

// follow keeps the hand away from the edge of the screen.
func (p *Play) follow() {
	x, y := int32(p.Cursor.X)*TileSize, int32(p.Cursor.Y)*TileSize
	const margin = viewMargin * TileSize
	p.look(min(max(p.View.X, x+TileSize+margin-MapArea.W), x-margin), min(max(p.View.Y, y+TileSize+margin-MapArea.H), y-margin))
}

func (p *Play) placeAt(at Point) Place {
	return Place{int((at.X + p.View.X) / TileSize), int((at.Y + p.View.Y) / TileSize)}
}

// touch moves the map or the hand.
func (p *Play) touch(in Input) {
	d := &p.drag
	if p.lesson > 0 && in.Tap != nil && LessonArea.Contains(*in.Tap) {
		return
	}
	if in.Tap != nil && MapArea.Contains(*in.Tap) {
		for _, s := range p.Signs() {
			if dx, dy := in.Tap.X-s.On.X, in.Tap.Y-s.On.Y; dx*dx+dy*dy < signSize*signSize {
				p.Cursor = s.At
				p.center(s.At)
				return
			}
		}
		*d = drag{on: true, start: *in.Tap, last: *in.Tap}
	}
	if !d.on {
		return
	}
	if in.Touch == nil {
		if !d.moved {
			p.Cursor = p.placeAt(d.last)
		}
		*d = drag{}
		return
	}
	if dx, dy := in.Touch.X-d.start.X, in.Touch.Y-d.start.Y; dx*dx+dy*dy > dragFrom*dragFrom {
		d.moved = true
	}
	if d.moved {
		p.look(p.View.X+d.last.X-in.Touch.X, p.View.Y+d.last.Y-in.Touch.Y)
		// the hand stays on the screen
		first, last := p.placeAt(Point{TileSize - 1, TileSize - 1}), p.placeAt(Point{MapArea.W - TileSize, MapArea.H - TileSize})
		p.Cursor = Place{min(max(p.Cursor.X, first.X), last.X), min(max(p.Cursor.Y, first.Y), last.Y)}
	}
	d.last = *in.Touch
}

// SignKind says what a sign at the edge points to.
type SignKind uint8

const (
	WishSign SignKind = iota
	FoeSign
	HomeSign
)

// Sign points to something that is not on the screen.
type Sign struct {
	Kind SignKind
	At   Place
	On   Point // where it stands on the screen
}

const signSize = 34 // so close a finger has to be

// events are the places that need the god now, the camp is always the last.
func (p *Play) events() []Sign {
	w := p.World
	var all []Sign
	if r := &w.Raid; len(r.Robots) > 0 { // the one that is closest to the camp
		at := r.Robots[0].At
		for _, m := range r.Robots {
			if m.At.far(w.Village.Home) < at.far(w.Village.Home) {
				at = m.At
			}
		}
		all = append(all, Sign{Kind: FoeSign, At: at})
	} else if r.Ship != nil {
		all = append(all, Sign{Kind: FoeSign, At: *r.Ship})
	}
	if w.Village.Wish != nil {
		all = append(all, Sign{Kind: WishSign, At: w.Village.Wish.At})
	}
	return append(all, Sign{Kind: HomeSign, At: w.Village.Home})
}

// Signs are those of the events that are not on the screen.
func (p *Play) Signs() []Sign {
	const edge = 26
	top := int32(edge)
	if p.lesson > 0 {
		top += LessonArea.H
	}
	var out []Sign
	for _, s := range p.events() {
		x, y := int32(s.At.X)*TileSize+TileSize/2-p.View.X, int32(s.At.Y)*TileSize+TileSize/2-p.View.Y
		if MapArea.Contains(Point{x, y}) {
			continue
		}
		s.On = Point{min(max(x, edge), MapArea.W-edge), min(max(y, top), MapArea.H-edge)}
		for _, o := range out { // side by side
			if dx, dy := s.On.X-o.On.X, s.On.Y-o.On.Y; dx*dx+dy*dy < 4*edge*edge {
				if o.On.X == edge || o.On.X == MapArea.W-edge {
					s.On.Y = o.On.Y + 2*edge
					if s.On.Y > MapArea.H-edge {
						s.On.Y = o.On.Y - 2*edge
					}
				} else {
					s.On.X = o.On.X + 2*edge
				}
			}
		}
		if s.On.X > PauseArea.X-edge { // the pause has its place there
			s.On.Y = max(s.On.Y, PauseArea.H+edge)
		}
		out = append(out, s)
	}
	return out
}

// jump leads from event to event.
func (p *Play) jump() {
	all := p.events()
	p.jumped++
	at := all[p.jumped%len(all)].At
	if at == p.Cursor && len(all) > 1 {
		p.jumped++
		at = all[p.jumped%len(all)].At
	}
	p.Cursor = at
	p.center(at)
}
