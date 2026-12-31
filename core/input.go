package core

import "time"

// Input is what the player did since the last picture. Every device only fills this in.
type Input struct {
	Up, Down, Left, Right bool // pressed just now
	Held                  Pad  // still down
	Confirm, Back, Pause  bool
	Force, Matter         bool // use a hand
	NextForce, NextMatter bool // put something else into it
	Faster                bool // change the pace of time
	Guide                 bool // open the book while playing
	Jump, Atlas           bool // to what needs the god, and the map of the world

	Tap   *Point // a finger that came down just now
	Touch *Point // where it is as long as it stays
}

// Pad are the four directions.
type Pad struct{ Up, Down, Left, Right bool }

func (p Pad) way() Place {
	var d Place
	if p.Right {
		d.X++
	}
	if p.Left {
		d.X--
	}
	if p.Down {
		d.Y++
	}
	if p.Up {
		d.Y--
	}
	return d
}

// Point is a place on the screen in pixels.
type Point struct{ X, Y int32 }

// Rect is an area on the screen in pixels.
type Rect struct{ X, Y, W, H int32 }

func (r Rect) Contains(p Point) bool {
	return p.X >= r.X && p.X < r.X+r.W && p.Y >= r.Y && p.Y < r.Y+r.H
}

const (
	repeatAfter = 260 * time.Millisecond
	repeatEvery = 70 * time.Millisecond
)

// repeater moves on while a direction is held.
type repeater struct {
	way  Place
	wait time.Duration
}

func (r *repeater) steps(in Input, dt time.Duration) Place {
	if way := (Pad{in.Up, in.Down, in.Left, in.Right}).way(); way != (Place{}) {
		r.way, r.wait = in.Held.way(), repeatAfter
		return way
	}
	held := in.Held.way()
	if held == (Place{}) || held != r.way {
		r.way, r.wait = held, repeatAfter
		return Place{}
	}
	if r.wait -= dt; r.wait > 0 {
		return Place{}
	}
	r.wait += repeatEvery
	r.wait = max(r.wait, 0) // after a hitch no jump
	return held
}
