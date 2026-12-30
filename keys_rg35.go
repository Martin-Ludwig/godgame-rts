//go:build rg35

package main

import (
	_ "embed"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The build for the RG 35 (tag rg35) shows the buttons as they look on the handheld,
// painted by art/keys.py.

//go:embed devices/rg35/keys.png
var keysPicture []byte

const showsKeys = true

var keysSheet rl.Texture2D

// padKeys are the names in the order of the picture.
var padKeys = []string{"A", "B", "X", "Y", "L1", "R1", "Start", "L2", "R2", "Select"}

// padKey draws the picture of a button with its middle at x, y.
func padKey(name string, x, y float32) {
	if keysSheet.ID == 0 {
		keysSheet = textureOf(keysPicture)
	}
	const w, h = 32, 16
	src := rl.Rectangle{Y: float32(slices.Index(padKeys, name) * h), Width: w, Height: h}
	rl.DrawTexturePro(keysSheet, src, rl.Rectangle{X: x - w, Y: y - h, Width: 2 * w, Height: 2 * h}, rl.Vector2{}, 0, rl.White)
}
