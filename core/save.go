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
//	5: with wishes, huts and clouds
const saveFormat = 5

type savedGame struct {
	Format int    `json:"format"`
	World  *World `json:"world"`
	Cursor Place  `json:"cursor"`
	Force  Force  `json:"force"`
	Matter Matter `json:"matter"`
}

func encode(p *Play) ([]byte, error) {
	return json.Marshal(savedGame{saveFormat, p.World, p.Cursor, p.Force, p.Matter})
}

func decode(data []byte) (*Play, error) {
	var s savedGame
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	if s.Format < 1 || s.Format > saveFormat {
		return nil, fmt.Errorf("unknown format %d", s.Format)
	}
	if s.World == nil || !s.Cursor.inside() || s.Force < 0 || s.Force >= forces || s.Matter < 0 || s.Matter >= matters || s.World.Wind > North || s.World.Outcome > Lost {
		return nil, errors.New("damaged")
	}
	if s.Format == 1 {
		s.World.settle()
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
	for _, t := range s.World.Tiles {
		if t.Ground > Rock || t.Plant > Tree || t.Thing > StatueThing {
			return nil, errors.New("damaged")
		}
	}
	return &Play{Speed: 1, World: s.World, Cursor: s.Cursor, Force: s.Force, Matter: s.Matter}, nil
}
