package main

import (
	"testing"

	"godgame/core"
)

func TestEveryIconHasAPicture(t *testing.T) {
	for icon := core.NoIcon + 1; icon < core.Icons; icon++ {
		if _, ok := emblems[icon]; !ok {
			t.Errorf("icon %d has none", icon)
		}
	}
}
