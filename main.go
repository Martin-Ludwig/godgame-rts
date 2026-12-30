// Godgame: the thin layer around core that opens the window, reads the devices and draws.
package main

import (
	"math/rand/v2"
	"time"

	"godgame/core"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.InitWindow(core.ScreenWidth, core.ScreenHeight, core.Title)
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)
	rl.SetExitKey(rl.KeyNull) // Esc means "back", quitting goes through the menu
	if showsKeys {
		rl.HideCursor() // the handheld has no mouse
	}

	g := core.NewGame(core.Options{CanQuit: canQuit, Store: newStore(), Seed: rand.Uint64, Newer: newer, Renew: renew})
	defer g.Save()
	beforeVanishing(g.Save)
	input := newInputReader()
	view := newView()
	for first := true; !rl.WindowShouldClose() && !g.Done(); first = false {
		dt := time.Duration(float64(rl.GetFrameTime()) * float64(time.Second))
		g.Update(input(), dt)

		rl.BeginDrawing()
		view.draw(g, dt)
		rl.EndDrawing()
		if first {
			started()
		}
	}
}
