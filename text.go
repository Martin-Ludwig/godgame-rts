package main

import (
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// wrap breaks s into lines of at most width pixels.
func wrap(s string, size, width int32) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		longer := strings.TrimSpace(line + " " + word)
		if line != "" && rl.MeasureText(longer, size) > width {
			lines = append(lines, line)
			longer = word
		}
		line = longer
	}
	return append(lines, line)
}
