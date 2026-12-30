package core

import "time"

// Pace notices when a device is too slow and takes effects away. If that does not help,
// they were not the reason (a phone that saves its battery shows 30 pictures a second
// whatever they cost) and everything comes back.
type Pace struct {
	Less int // 0: everything, 1: no clouds, 2: no moving water and sparks either

	passed  time.Duration
	frames  int
	before  time.Duration // for one picture, before something was taken away
	settled bool
}

const (
	paceSpan = 3 * time.Second
	paceSlow = time.Second / 50 // 60 pictures a second are the aim
	paceMost = 2
)

// Tick is told how long each picture took.
func (p *Pace) Tick(dt time.Duration) {
	if p.settled || dt > 250*time.Millisecond { // nobody was looking
		return
	}
	p.passed += dt
	p.frames++
	if p.passed < paceSpan {
		return
	}
	took := p.passed / time.Duration(p.frames)
	p.passed, p.frames = 0, 0
	if p.before > 0 && took > p.before*85/100 {
		p.Less--
		p.settled = true
		return
	}
	p.before = 0
	if took > paceSlow && p.Less < paceMost {
		p.before = took
		p.Less++
	}
}
