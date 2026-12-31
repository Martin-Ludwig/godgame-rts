package core

// The screen is always 640x480, whatever it is shown on. What a finger presses is at
// least 72 pixels high.
const (
	ScreenWidth  = 640
	ScreenHeight = 480
	TileSize     = 32

	StripTop = 12 * TileSize // the line that describes the tile
	BarTop   = StripTop + 24
)

// The bar below the part of the map that is shown: both hands, a button beside each that changes what it holds,
// and the guide between them.
var (
	MapArea        = Rect{0, 0, ScreenWidth, StripTop}
	NextForceArea  = Rect{0, BarTop, 80, 72}
	ForceArea      = Rect{80, BarTop, 196, 72}
	GuideArea      = Rect{276, BarTop, 88, 72}
	PauseArea      = Rect{ScreenWidth - 72, 0, 72, 72} // on the map
	MatterArea     = Rect{364, BarTop, 196, 72}
	NextMatterArea = Rect{560, BarTop, 80, 72}
)

// LessonArea is above the map while the player learns.
var LessonArea = Rect{0, 0, ScreenWidth - 72, 84}

// AtlasArea shows the whole world at once.
var AtlasArea = Rect{(ScreenWidth - Width*AtlasSize) / 2, 6, Width * AtlasSize, Height * AtlasSize}

// AtlasSize is a tile there.
const AtlasSize = 10
