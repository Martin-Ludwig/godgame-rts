package main

import rl "github.com/gen2brain/raylib-go/raylib"

// The cells of assets/tiles.png, in the order of art/tiles.py.
const (
	cellSeed = iota
	cellSprout
	cellStone
	cellOre
	cellFire
	cellFire2
	cellWater
	cellEarth
	cellAir
	cellSoil
	cellSpring
	cellFruit
	cellFruit2
	cellPerson
	cellPerson2
	cellChild
	cellChild2
	cellThirst
	cellHunger
	cellLook
	cellFlee
	cellRobot
	cellRobot2
	cellStoneGolem
	cellStoneGolem2
	cellOreGolem
	cellOreGolem2
	cellShadow
	cellHeart
	cellBubble
	cellSite
	cellOrc
	cellOrc2
	cellWolf
	cellWolf2
	cellWishSign
	cellFoeSign
	cellHomeSign
)

// The large pictures in the row below, for what is higher than a tile.
const (
	bigTree = iota
	bigTree2
	bigFir
	bigCamp
	bigShip
	bigHut
	bigStatue
	bigStatue2
	bigStatue3
	bigCloud
	bigStorm
	bigDen
	bigOrcCamp
	bigFortress
	bigRuin
)

const (
	cellSize  = 16
	bigWidth  = 32
	bigHeight = 28
	seam      = 0.05 // keeps the neighbor out of a cell that lies between two pixels
)

// plain are the colors that stand for the cells until the picture is there.
var plain = [...]rl.Color{
	cellSeed: {R: 196, G: 142, B: 72, A: 255}, cellSprout: {R: 150, G: 214, B: 84, A: 255},
	cellStone: {R: 170, G: 170, B: 182, A: 255},
	cellOre:   {R: 250, G: 176, B: 62, A: 255}, cellFire: {R: 214, G: 62, B: 40, A: 255},
	cellFire2: {R: 250, G: 146, B: 48, A: 255}, cellWater: {R: 72, G: 144, B: 226, A: 255},
	cellEarth: {R: 138, G: 96, B: 62, A: 255}, cellAir: {R: 226, G: 240, B: 246, A: 255},
	cellSoil: {R: 104, G: 66, B: 44, A: 255}, cellSpring: {R: 72, G: 144, B: 226, A: 255},
	cellFruit:  {R: 232, G: 66, B: 62, A: 255},
	cellFruit2: {R: 232, G: 66, B: 62, A: 255}, cellPerson: {R: 250, G: 206, B: 120, A: 255},
	cellPerson2: {R: 250, G: 206, B: 120, A: 255}, cellChild: {R: 255, G: 232, B: 190, A: 255},
	cellChild2: {R: 255, G: 232, B: 190, A: 255},
	cellThirst: {R: 50, G: 118, B: 210, A: 255}, cellHunger: {R: 222, G: 52, B: 52, A: 255},
	cellLook: {R: 52, G: 190, B: 178, A: 255}, cellFlee: {R: 204, G: 40, B: 40, A: 255},
	cellRobot:      {R: 242, G: 122, B: 38, A: 255},
	cellRobot2:     {R: 242, G: 122, B: 38, A: 255},
	cellStoneGolem: {R: 150, G: 150, B: 164, A: 255}, cellStoneGolem2: {R: 150, G: 150, B: 164, A: 255},
	cellOreGolem: {R: 186, G: 116, B: 58, A: 255}, cellOreGolem2: {R: 186, G: 116, B: 58, A: 255},
	cellShadow: {}, cellHeart: {R: 232, G: 66, B: 92, A: 255}, cellBubble: {R: 250, G: 244, B: 228, A: 255}, cellSite: {R: 190, G: 136, B: 84, A: 255},
	cellOrc: {R: 106, G: 148, B: 74, A: 255}, cellOrc2: {R: 106, G: 148, B: 74, A: 255}, cellWolf: {R: 120, G: 122, B: 138, A: 255}, cellWolf2: {R: 120, G: 122, B: 138, A: 255},
	cellWishSign: {R: 250, G: 196, B: 80, A: 255}, cellFoeSign: {R: 224, G: 74, B: 48, A: 255}, cellHomeSign: {R: 72, G: 144, B: 226, A: 255},
}

// tiles is the picture with all cells. In the browser it may come after the game has
// started, so everything is drawn with plain colors until then.
type tiles struct{ texture rl.Texture2D }

func (t *tiles) ready() bool {
	if t.texture.ID == 0 {
		if data := picture("tiles"); data != nil {
			t.texture = textureOf(data)
		}
	}
	return t.texture.ID != 0
}

// draw paints a cell with its upper left corner at x, y and size pixels wide.
func (t *tiles) draw(cell int, x, y, size float32, tint rl.Color) {
	to := rl.Rectangle{X: x, Y: y, Width: size, Height: size}
	if t.ready() {
		rl.DrawTexturePro(t.texture, rl.Rectangle{X: float32(cell*cellSize) + seam, Width: cellSize - 2*seam, Height: cellSize}, to, rl.Vector2{}, 0, tint)
		return
	}
	rl.DrawRectangleRec(rl.Rectangle{X: x + size/4, Y: y + size/4, Width: size / 2, Height: size / 2}, plain[cell])
}

// big paints a large picture that stands with the middle of its lower edge at x, y.
func (t *tiles) big(cell int, x, y float32, tint rl.Color) { t.leaning(cell, x, y, 0, tint) }

// leaning paints it turned around its feet by some degrees.
func (t *tiles) leaning(cell int, x, y, lean float32, tint rl.Color) {
	const wide, high = 2 * bigWidth, 2 * bigHeight
	if t.ready() {
		rl.DrawTexturePro(t.texture, rl.Rectangle{X: float32(cell*bigWidth) + seam, Y: cellSize + seam, Width: bigWidth - 2*seam, Height: bigHeight - seam},
			rl.Rectangle{X: x, Y: y, Width: wide, Height: high}, rl.Vector2{X: wide / 2, Y: high}, lean, tint)
		return
	}
	rl.DrawRectangleRec(rl.Rectangle{X: x - 10, Y: y - 24, Width: 20, Height: 24}, plainBig[cell])
}

// part paints a large picture in any size, with its upper left corner at x, y.
func (t *tiles) part(cell int, x, y, wide, high float32) {
	if t.ready() {
		rl.DrawTexturePro(t.texture, rl.Rectangle{X: float32(cell*bigWidth) + seam, Y: cellSize + seam, Width: bigWidth - 2*seam, Height: bigHeight - seam},
			rl.Rectangle{X: x, Y: y, Width: wide, Height: high}, rl.Vector2{}, 0, rl.White)
	}
}

var plainBig = [...]rl.Color{
	bigTree: {R: 40, G: 104, B: 62, A: 255}, bigTree2: {R: 40, G: 104, B: 62, A: 255}, bigFir: {R: 32, G: 84, B: 66, A: 255},
	bigCamp: {R: 222, G: 156, B: 62, A: 255}, bigShip: {R: 112, G: 118, B: 134, A: 255},
	bigHut: {R: 190, G: 124, B: 52, A: 255}, bigStatue: {R: 170, G: 170, B: 182, A: 255}, bigStatue2: {R: 170, G: 170, B: 182, A: 255},
	bigStatue3: {R: 170, G: 170, B: 182, A: 255}, bigCloud: {R: 214, G: 222, B: 236, A: 255}, bigStorm: {R: 92, G: 94, B: 122, A: 255},
	bigDen: {R: 112, G: 112, B: 126, A: 255}, bigOrcCamp: {R: 92, G: 62, B: 104, A: 255}, bigFortress: {R: 150, G: 156, B: 172, A: 255}, bigRuin: {R: 170, G: 162, B: 158, A: 255},
}

func textureOf(png []byte) rl.Texture2D {
	image := rl.LoadImageFromMemory(".png", png, int32(len(png)))
	defer rl.UnloadImage(image)
	return rl.LoadTextureFromImage(image)
}
