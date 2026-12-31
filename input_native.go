//go:build !js

package main

import (
	"slices"

	"godgame/core"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Desktop and RG 35: keyboard and gamepad, plus the mouse as a stand-in for touch.

const canQuit = true

func onlyTouch() bool { return false }

const (
	gamepad   = 0 // the first one
	stickDead = 0.5
)

// binding lists every key and gamepad button that means the same.
type binding struct{ keys, buttons []int32 }

var (
	bindUp         = binding{[]int32{rl.KeyUp, rl.KeyW}, []int32{rl.GamepadButtonLeftFaceUp}}
	bindDown       = binding{[]int32{rl.KeyDown, rl.KeyS}, []int32{rl.GamepadButtonLeftFaceDown}}
	bindLeft       = binding{[]int32{rl.KeyLeft, rl.KeyA}, []int32{rl.GamepadButtonLeftFaceLeft}}
	bindRight      = binding{[]int32{rl.KeyRight, rl.KeyD}, []int32{rl.GamepadButtonLeftFaceRight}}
	bindConfirm    = binding{[]int32{rl.KeyEnter, rl.KeySpace}, []int32{rl.GamepadButtonRightFaceDown}}
	bindBack       = binding{[]int32{rl.KeyEscape, rl.KeyBackspace}, []int32{rl.GamepadButtonRightFaceRight}}
	bindPause      = binding{[]int32{rl.KeyP}, []int32{rl.GamepadButtonMiddleRight}}
	bindForce      = binding{[]int32{rl.KeyQ}, []int32{rl.GamepadButtonLeftTrigger1}}
	bindMatter     = binding{[]int32{rl.KeyE}, []int32{rl.GamepadButtonRightTrigger1}}
	bindNextForce  = binding{[]int32{rl.KeyOne}, []int32{rl.GamepadButtonLeftTrigger2}}
	bindFaster     = binding{[]int32{rl.KeyT}, []int32{rl.GamepadButtonMiddleLeft}}
	bindNextMatter = binding{[]int32{rl.KeyTwo}, []int32{rl.GamepadButtonRightTrigger2}}
	bindJump       = binding{[]int32{rl.KeyTab}, []int32{rl.GamepadButtonRightFaceLeft}}
	bindGuide      = binding{[]int32{rl.KeyH}, nil}
	bindAtlas      = binding{[]int32{rl.KeyM}, []int32{rl.GamepadButtonRightFaceUp}}
)

func (b binding) any(key, button func(int32) bool) bool {
	return slices.ContainsFunc(b.keys, key) || rl.IsGamepadAvailable(gamepad) && slices.ContainsFunc(b.buttons, button)
}

func (b binding) pressed() bool {
	return b.any(rl.IsKeyPressed, func(button int32) bool { return rl.IsGamepadButtonPressed(gamepad, button) })
}

func (b binding) down() bool {
	return b.any(rl.IsKeyDown, func(button int32) bool { return rl.IsGamepadButtonDown(gamepad, button) })
}

// readStick takes the left stick for a pad with four directions.
func readStick() core.Pad {
	if !rl.IsGamepadAvailable(gamepad) {
		return core.Pad{}
	}
	x := rl.GetGamepadAxisMovement(gamepad, rl.GamepadAxisLeftX)
	y := rl.GetGamepadAxisMovement(gamepad, rl.GamepadAxisLeftY)
	return core.Pad{Up: y < -stickDead, Down: y > stickDead, Left: x < -stickDead, Right: x > stickDead}
}

// newInputReader returns a function that reads the input of the current picture.
func newInputReader() func() core.Input {
	var stick core.Pad
	return func() core.Input {
		before := stick
		stick = readStick()
		in := core.Input{
			Up:    bindUp.pressed() || stick.Up && !before.Up,
			Down:  bindDown.pressed() || stick.Down && !before.Down,
			Left:  bindLeft.pressed() || stick.Left && !before.Left,
			Right: bindRight.pressed() || stick.Right && !before.Right,
			Held: core.Pad{Up: bindUp.down() || stick.Up, Down: bindDown.down() || stick.Down,
				Left: bindLeft.down() || stick.Left, Right: bindRight.down() || stick.Right},
			Confirm:    bindConfirm.pressed(),
			Back:       bindBack.pressed(),
			Pause:      bindPause.pressed(),
			Force:      bindForce.pressed(),
			Matter:     bindMatter.pressed(),
			NextForce:  bindNextForce.pressed(),
			NextMatter: bindNextMatter.pressed(),
			Faster:     bindFaster.pressed(),
			Jump:       bindJump.pressed(),
			Guide:      bindGuide.pressed(),
			Atlas:      bindAtlas.pressed(),
		}
		mouse := core.Point{X: rl.GetMouseX(), Y: rl.GetMouseY()}
		if rl.IsMouseButtonDown(rl.MouseButtonLeft) {
			in.Touch = &mouse
		}
		if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			in.Tap = &mouse
		}
		return in
	}
}

// beforeVanishing has nothing to do here: main saves when the window closes.
func beforeVanishing(func()) {}
