package main

import (
	"strings"
	"sync"
	"syscall/js"

	"godgame/core"
)

// Browser: touch, and on a computer the keyboard and the mouse.

const canQuit = false

// onlyTouch reports whether this is a phone or tablet, where nobody presses keys.
var onlyTouch = sync.OnceValue(func() bool {
	return js.Global().Call("matchMedia", "(pointer: coarse)").Get("matches").Bool()
})

// keys are the inputs by the name the browser has for a key.
var keys = map[string]core.Input{
	"arrowup": {Up: true}, "arrowdown": {Down: true}, "arrowleft": {Left: true}, "arrowright": {Right: true},
	"w": {Up: true}, "s": {Down: true}, "a": {Left: true}, "d": {Right: true},
	"enter": {Confirm: true}, " ": {Confirm: true},
	"escape": {Back: true}, "backspace": {Back: true},
	"p": {Pause: true},
	"q": {Force: true}, "e": {Matter: true},
	"1": {NextForce: true}, "2": {NextMatter: true},
	"t": {Faster: true}, "tab": {Jump: true}, "m": {Atlas: true}, "h": {Guide: true},
}

// newInputReader returns a function that reads the input of the current picture. It
// listens to the browser directly, so a short tap between two pictures is not lost.
func newInputReader() func() core.Input {
	var (
		waiting []core.Input
		held    core.Pad
		finger  *core.Point
		pointer = -1 // the finger that came first
	)
	document := js.Global().Get("document")
	canvas := document.Call("getElementById", "canvas")
	listen := func(target js.Value, event string, do func(e js.Value)) {
		target.Call("addEventListener", event, js.FuncOf(func(_ js.Value, args []js.Value) any {
			do(args[0])
			return nil
		}))
	}
	point := func(e js.Value) *core.Point {
		rect := canvas.Call("getBoundingClientRect") // the canvas is scaled by CSS
		x := (e.Get("clientX").Float() - rect.Get("left").Float()) * core.ScreenWidth / rect.Get("width").Float()
		y := (e.Get("clientY").Float() - rect.Get("top").Float()) * core.ScreenHeight / rect.Get("height").Float()
		return &core.Point{X: int32(x), Y: int32(y)}
	}
	listen(document, "pointerdown", func(e js.Value) {
		at := point(e)
		waiting = append(waiting, core.Input{Tap: at})
		if finger == nil {
			finger, pointer = at, e.Get("pointerId").Int()
		}
	})
	listen(document, "pointermove", func(e js.Value) {
		if finger != nil && e.Get("pointerId").Int() == pointer {
			finger = point(e)
		}
	})
	for _, event := range [...]string{"pointerup", "pointercancel"} {
		listen(document, event, func(e js.Value) {
			if e.Get("pointerId").Int() == pointer {
				finger, pointer = nil, -1
			}
		})
	}

	hold := func(in core.Input, down bool) {
		held.Up = held.Up && !in.Up || in.Up && down
		held.Down = held.Down && !in.Down || in.Down && down
		held.Left = held.Left && !in.Left || in.Left && down
		held.Right = held.Right && !in.Right || in.Right && down
	}
	listen(document, "keydown", func(e js.Value) {
		in, known := keys[strings.ToLower(e.Get("key").String())]
		if !known || e.Get("ctrlKey").Bool() || e.Get("metaKey").Bool() || e.Get("altKey").Bool() {
			return
		}
		e.Call("preventDefault")
		if !e.Get("repeat").Bool() {
			waiting = append(waiting, in)
			hold(in, true)
		}
	})
	listen(document, "keyup", func(e js.Value) { hold(keys[strings.ToLower(e.Get("key").String())], false) })
	listen(js.Global(), "blur", func(js.Value) { held, finger, pointer = core.Pad{}, nil, -1 }) // nobody tells when it ends

	return func() core.Input {
		var in core.Input
		if len(waiting) > 0 {
			in, waiting = waiting[0], waiting[1:]
		}
		in.Held, in.Touch = held, finger
		return in
	}
}

// beforeVanishing saves when the page is closed or put aside. A phone may end it then.
func beforeVanishing(save func()) {
	document := js.Global().Get("document")
	document.Call("addEventListener", "visibilitychange", js.FuncOf(func(js.Value, []js.Value) any {
		if document.Get("hidden").Bool() {
			save()
		}
		return nil
	}))
}
