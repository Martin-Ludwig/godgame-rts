package main

import (
	"errors"
	"sync"
	"syscall/js"
	"time"
)

// Browser: the pictures are files beside app.wasm. They come while the game is already
// running, so it starts fast and an update needs only the start files.

var pictures = []string{"tiles"}

var shelf struct {
	sync.Mutex
	files map[string][]byte
}

// started is called once the first picture of the game is on the screen.
func started() {
	tell("playing")
	go func() {
		for missing := pictures; len(missing) > 0; {
			var again []string
			for _, name := range missing {
				data, err := download("assets/" + name + ".png")
				if err != nil {
					again = append(again, name)
					continue
				}
				shelf.Lock()
				if shelf.files == nil {
					shelf.files = map[string][]byte{}
				}
				shelf.files[name] = data
				shelf.Unlock()
			}
			if missing = again; len(missing) > 0 {
				time.Sleep(5 * time.Second)
			}
		}
		tell("stocked") // the page stores the rest for offline use
	}()
}

func tell(event string) {
	js.Global().Call("dispatchEvent", js.Global().Get("Event").New(event))
}

func picture(name string) []byte {
	shelf.Lock()
	defer shelf.Unlock()
	return shelf.files[name]
}

func download(url string) ([]byte, error) {
	signal := js.Global().Get("AbortSignal").Call("timeout", 30000)
	response, err := settle(js.Global().Call("fetch", url, map[string]any{"signal": signal}))
	if err != nil {
		return nil, err
	}
	if !response.Get("ok").Bool() {
		return nil, errors.New(url + ": " + response.Get("status").String())
	}
	buffer, err := settle(response.Call("arrayBuffer"))
	if err != nil {
		return nil, err
	}
	array := js.Global().Get("Uint8Array").New(buffer)
	data := make([]byte, array.Length())
	js.CopyBytesToGo(data, array)
	return data, nil
}

// settle waits for a JavaScript promise.
func settle(promise js.Value) (js.Value, error) {
	type outcome struct {
		value js.Value
		err   error
	}
	done := make(chan outcome, 1)
	kept := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- outcome{value: args[0]}
		return nil
	})
	defer kept.Release()
	broken := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- outcome{err: errors.New(args[0].Call("toString").String())}
		return nil
	})
	defer broken.Release()
	promise.Call("then", kept, broken)
	o := <-done
	return o.value, o.err
}
