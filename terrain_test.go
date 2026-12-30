package main

import (
	"bytes"
	"image/png"
	"os"
	"testing"

	"godgame/core"
)

// The land is only a picture of the rules: what a tile is has to stand in its middle.
func TestMiddlesStayWhatTheyAre(t *testing.T) {
	land, wrong, all := newTerrain(), 0, 0
	for seed := range uint64(20) {
		w := core.NewWorld(seed)
		land.notice(w)
		for i := range w.Tiles {
			x, y := i%core.Width*grain+grain/2, i/core.Width*grain+grain/2
			h, is := land.height(land.at(x, y).steep()), core.Sea
			switch {
			case h >= rockStep:
				is = core.Rock
			case h >= meadowStep:
				is = core.Meadow
			case h >= beachStep:
				is = core.Sand
			}
			if all++; is != w.Tiles[i].Ground {
				wrong++
			}
		}
	}
	t.Logf("%d of %d are something else", wrong, all)
	if wrong > all/100 {
		t.Error("too many")
	}
}

func TestPicturesHaveAllCells(t *testing.T) {
	data, err := os.ReadFile("assets/tiles.png")
	if err != nil {
		t.Fatal(err)
	}
	picture, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if picture.Width != len(plain)*cellSize || picture.Height != cellSize+bigHeight {
		t.Errorf("%dx%d does not fit pictures.go", picture.Width, picture.Height)
	}
}

func BenchmarkWholeLand(b *testing.B) {
	land, w := newTerrain(), core.NewWorld(3)
	land.notice(w)
	for range b.N {
		for i := range w.Tiles {
			land.paint(i%core.Width, i/core.Width)
		}
	}
}
