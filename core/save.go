package core

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Store keeps the saved game. Every device has its own.
type Store interface {
	Load() ([]byte, error) // nil without an error if there is none
	Save([]byte) error
	Aside([]byte) error // keeps a saved game that this version cannot read
}

// saveFormat rises when older versions of the game could no longer read the file.
// Whoever raises it teaches decode the format before: an update never loses a world.
//
//	1: the island alone, until 0.1
//	2: with people and a spring
//	3: with the machine people
//	4: with golems
//	5: with wishes, huts and clouds, until 0.6
//	6: the island is part of a large world
const saveFormat = 6

type savedGame struct {
	Format int    `json:"format"`
	World  *World `json:"world"`
	Cursor Place  `json:"cursor"`
	Force  Force  `json:"force"`
	Matter Matter `json:"matter"`
	Lesson int    `json:"lesson,omitempty"`
}

func encode(p *Play) ([]byte, error) {
	return json.Marshal(savedGame{saveFormat, p.World, p.Cursor, p.Force, p.Matter, p.lesson})
}

func decode(data []byte) (*Play, error) {
	var s savedGame
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	if s.Format < 1 || s.Format > saveFormat {
		return nil, fmt.Errorf("unknown format %d", s.Format)
	}
	if s.World != nil && s.Format < 6 {
		s.Cursor = s.World.widen(s.Cursor)
	}
	if s.World == nil || !s.Cursor.inside() || s.Force < 0 || s.Force >= forces || s.Matter < 0 || s.Matter >= matters || s.World.Wind > North || s.World.Outcome > Lost {
		return nil, errors.New("damaged")
	}
	if s.Format == 1 {
		s.World.settle()
	}
	if s.Format < 6 {
		if !s.World.Village.Home.inside() {
			return nil, errors.New("damaged")
		}
		s.World.connect()
		s.World.populate()
	}
	if s.Format < 3 {
		s.World.Raid = Raid{Lands: s.World.Tick + firstRaid}
	}
	if c := s.World.Cloud; c != nil && (c.Drift == Calm || c.Drift > North) {
		return nil, errors.New("damaged")
	}
	if !s.World.Village.valid() || !s.World.Raid.valid() {
		return nil, errors.New("damaged")
	}
	for _, l := range s.World.Lairs {
		if !l.At.inside() || l.Kind >= lairKinds {
			return nil, errors.New("damaged")
		}
		for _, b := range l.Beasts {
			if !b.At.inside() || !b.From.inside() || b.Kind > Wolf || b.Duty > Lurk {
				return nil, errors.New("damaged")
			}
		}
	}
	for _, f := range s.World.Finds {
		if !f.At.inside() || f.Kind >= findKinds {
			return nil, errors.New("damaged")
		}
	}
	for _, t := range s.World.Tiles {
		if t.Ground > Rock || t.Plant > Tree || t.Thing > LairThing {
			return nil, errors.New("damaged")
		}
	}
	p := &Play{Speed: 1, World: s.World, Cursor: s.Cursor, Force: s.Force, Matter: s.Matter}
	if s.Lesson > 0 && s.Lesson <= len(lessons) {
		p.teach(s.Lesson)
	}
	p.center(p.Cursor)
	return p, nil
}

// The island was the whole map until 0.6.
const (
	islandWidth  = 20
	islandHeight = 12
)

// widen puts the old island into the middle of a new world. It returns where a place of
// the old map is now.
func (w *World) widen(cursor Place) Place {
	shift := Place{(Width - islandWidth) / 2, (Height - islandHeight) / 2}
	move := func(p *Place) { *p = p.plus(shift) }
	tiles, mind := w.Tiles, w.Village.Mind
	w.Tiles, w.Village.Mind = [Height * Width]Tile{}, [Height * Width]int{}
	w.raise()
	for i := range islandWidth * islandHeight {
		p := Place{i % islandWidth, i / islandWidth}.plus(shift)
		*w.At(p) = tiles[i]
		w.Village.Mind[p.Y*Width+p.X] = mind[i] | glimpsed
	}
	v := &w.Village
	move(&v.Home)
	for i := range v.People {
		move(&v.People[i].At)
		move(&v.People[i].From)
		move(&v.People[i].Mark)
	}
	for i := range v.Golems {
		move(&v.Golems[i].At)
		move(&v.Golems[i].From)
	}
	for i := range w.Raid.Robots {
		move(&w.Raid.Robots[i].At)
		move(&w.Raid.Robots[i].From)
	}
	if w.Raid.Ship != nil {
		move(w.Raid.Ship)
	}
	if v.Wish != nil {
		move(&v.Wish.At)
	}
	if v.Site != nil {
		move(&v.Site.At)
	}
	w.Cloud, w.Bolt = nil, Bolt{}
	return cursor.plus(shift)
}
