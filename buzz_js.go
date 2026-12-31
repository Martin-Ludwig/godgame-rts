package main

import "syscall/js"

// buzz lets a phone tremble for so many milliseconds. Not every browser can do it.
func buzz(ms int) {
	if n := js.Global().Get("navigator"); n.Get("vibrate").Truthy() {
		n.Call("vibrate", ms)
	}
}
