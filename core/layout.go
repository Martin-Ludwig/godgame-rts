package core

// The screen is always 640x480, whatever it is shown on. What a finger presses is at
// least 72 pixels high.
const (
	ScreenWidth  = 640
	ScreenHeight = 480
	TileSize     = 32

	StripTop = Height * TileSize // the line that describes the tile
	BarTop   = StripTop + 24
)

// The bar below the map: both hands, a button beside each that changes what it holds,
// and the pause between them.
var (
	MapArea        = Rect{0, 0, Width * TileSize, Height * TileSize}
	NextForceArea  = Rect{0, BarTop, 80, 72}
	ForceArea      = Rect{80, BarTop, 196, 72}
	PauseArea      = Rect{276, BarTop, 88, 72}
	MatterArea     = Rect{364, BarTop, 196, 72}
	NextMatterArea = Rect{560, BarTop, 80, 72}
)

// placeAt is the tile below a point of the map.
func placeAt(p Point) Place { return Place{int(p.X / TileSize), int(p.Y / TileSize)} }
