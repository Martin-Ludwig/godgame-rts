package core

import "strconv"

// The lessons teach the game while it is played. Each one asks for a single thing and
// ends as soon as it was done. Until the last one no machines come.

// lesson is one of them.
type lesson struct {
	text  string
	begin func(p *Play)
	done  func(p *Play) bool
	hand  func(p *Play) (Force, Matter) // what is needed, -1 for nothing
}

// learning is what the current lesson has seen so far. It is not saved: after a start
// the lesson simply begins again.
type learning struct {
	begun  bool
	view   Point
	cursor Place
	count  int
	force  Force // of the deeds since the lesson began, -1 for none
	matter Matter
	at     Place
}

const (
	noForce  Force  = -1
	noMatter Matter = -1
)

func only(f Force, m Matter) func(*Play) (Force, Matter) {
	return func(*Play) (Force, Matter) { return f, m }
}

var lessons = []lesson{
	{
		text: lessonLook,
		done: func(p *Play) bool {
			dx, dy := p.View.X-p.learn.view.X, p.View.Y-p.learn.view.Y
			return max(dx, -dx, dy, -dy) >= 2*TileSize || p.Cursor.far(p.learn.cursor) >= 4
		},
	},
	{
		text: lessonWater,
		done: func(p *Play) bool { return p.learn.force == Water && p.World.At(p.learn.at).Ground == Meadow },
		hand: only(Water, noMatter),
	},
	{
		text: lessonSeed,
		done: func(p *Play) bool { return p.learn.matter == Seed && p.World.At(p.learn.at).Plant != NoPlant },
		hand: only(noForce, Seed),
	},
	{
		text: lessonAir,
		done: func(p *Play) bool { return p.learn.force == Air },
		hand: only(Air, noMatter),
	},
	{
		text: lessonWish,
		begin: func(p *Play) {
			p.learn.count = p.World.Village.Faith
			p.World.Village.NextWish = p.World.Tick
		},
		done: func(p *Play) bool { return p.World.Village.Faith > p.learn.count },
		hand: func(p *Play) (Force, Matter) {
			if wish := p.World.Village.Wish; wish != nil {
				return wish.Kind.needs()
			}
			return noForce, noMatter
		},
	},
	{
		text:  lessonGolem,
		begin: func(p *Play) { p.learn.count = p.World.Village.Shaped },
		done: func(p *Play) bool {
			v := &p.World.Village
			v.Store = max(v.Store, shapeCost)            // so that it does not fail for want of food
			return v.Shaped > p.learn.count || !v.room() // there are enough already
		},
		hand: only(noForce, Stone),
	},
	{
		text: lessonMist,
		done: func(p *Play) bool {
			if p.learn.force == noForce && p.learn.matter == noMatter {
				return false
			}
			for y := -edgeOfMist; y <= edgeOfMist; y++ {
				for x := -edgeOfMist; x <= edgeOfMist; x++ {
					if q := p.learn.at.plus(Place{x, y}); q.inside() && !p.World.Village.Sees(q) {
						return true
					}
				}
			}
			return false
		},
	},
	{
		text:  lessonGuide,
		begin: func(p *Play) { p.read = false },
		done:  func(p *Play) bool { return p.read },
	},
}

// needs says what grants a wish.
func (k WishKind) needs() (Force, Matter) {
	switch k {
	case RainWish:
		return Water, noMatter
	case SeedWish:
		return noForce, Seed
	case HutWish:
		return noForce, Stone
	}
	return noForce, Ore
}

// Lesson returns the heading and the text of the current lesson.
func (p *Play) Lesson() (heading, text string, ok bool) {
	if p.lesson == 0 {
		return "", "", false
	}
	return textLesson + " " + strconv.Itoa(p.lesson) + textOf + strconv.Itoa(len(lessons)), lessons[p.lesson-1].text, true
}

// Hint is the button that the lesson needs next.
func (p *Play) Hint() (Rect, bool) {
	if p.lesson == 0 {
		return Rect{}, false
	}
	l := lessons[p.lesson-1]
	if l.hand == nil {
		return PauseArea, p.lesson == len(lessons)
	}
	switch f, m := l.hand(p); {
	case f != noForce && f != p.Force:
		return NextForceArea, true
	case f != noForce:
		return ForceArea, true
	case m != noMatter && m != p.Matter:
		return NextMatterArea, true
	case m != noMatter:
		return MatterArea, true
	}
	return Rect{}, false
}

func (p *Play) teach(number int) {
	p.lesson = number
	p.learn = learning{}
}

// learnt looks whether the lesson is done and goes on to the next one.
func (p *Play) learnt() {
	if p.lesson == 0 {
		return
	}
	w := p.World
	if w.Raid.Ship == nil && len(w.Raid.Robots) == 0 {
		w.Raid.Lands = max(w.Raid.Lands, w.Tick+afterLessons)
	}
	l := lessons[p.lesson-1]
	if !p.learn.begun {
		p.learn = learning{begun: true, view: p.View, cursor: p.Cursor, force: noForce, matter: noMatter}
		if l.begin != nil {
			l.begin(p)
		}
	}
	if !l.done(p) {
		return
	}
	if p.lesson == len(lessons) {
		p.teach(0)
		p.say(sayLearnt)
		return
	}
	p.teach(p.lesson + 1)
	p.say(sayRight)
}
