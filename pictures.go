package main

import rl "github.com/gen2brain/raylib-go/raylib"

// The cells of assets/tiles.png, in the order of art/tiles.py.
const (
	cellSea = iota
	cellSea2
	cellSand
	cellDry
	cellMeadow
	cellRock
	cellSeed
	cellSprout
	cellTree
	cellStone
	cellOre
	cellFire
	cellFire2
	cellWater
	cellEarth
	cellAir
	cellSoil
	cellSpring
	cellPuddle
	cellFruit
	cellFruit2
	cellPerson
	cellPerson2
	cellChild
	cellChild2
	cellCamp
	cellThirst
	cellHunger
	cellLook
	cellFlee
	cellShip
	cellRobot
	cellRobot2
	cellStoneGolem
	cellStoneGolem2
	cellOreGolem
	cellOreGolem2
)

const cellSize = 16

// plain are the colors that stand for the cells until the picture is there.
var plain = [...]rl.Color{
	cellSea: {R: 44, G: 92, B: 158, A: 255}, cellSea2: {R: 44, G: 92, B: 158, A: 255},
	cellSand: {R: 222, G: 196, B: 134, A: 255}, cellDry: {R: 152, G: 158, B: 84, A: 255},
	cellMeadow: {R: 92, G: 150, B: 74, A: 255}, cellRock: {R: 112, G: 112, B: 126, A: 255},
	cellSeed: {R: 196, G: 142, B: 72, A: 255}, cellSprout: {R: 150, G: 214, B: 84, A: 255},
	cellTree: {R: 40, G: 104, B: 62, A: 255}, cellStone: {R: 170, G: 170, B: 182, A: 255},
	cellOre: {R: 250, G: 176, B: 62, A: 255}, cellFire: {R: 214, G: 62, B: 40, A: 255},
	cellFire2: {R: 250, G: 146, B: 48, A: 255}, cellWater: {R: 72, G: 144, B: 226, A: 255},
	cellEarth: {R: 138, G: 96, B: 62, A: 255}, cellAir: {R: 226, G: 240, B: 246, A: 255},
	cellSoil: {R: 104, G: 66, B: 44, A: 255}, cellSpring: {R: 72, G: 144, B: 226, A: 255},
	cellPuddle: {R: 72, G: 134, B: 206, A: 255}, cellFruit: {R: 232, G: 66, B: 62, A: 255},
	cellFruit2: {R: 232, G: 66, B: 62, A: 255}, cellPerson: {R: 250, G: 206, B: 120, A: 255},
	cellPerson2: {R: 250, G: 206, B: 120, A: 255}, cellChild: {R: 255, G: 232, B: 190, A: 255},
	cellChild2: {R: 255, G: 232, B: 190, A: 255}, cellCamp: {R: 222, G: 156, B: 62, A: 255},
	cellThirst: {R: 50, G: 118, B: 210, A: 255}, cellHunger: {R: 222, G: 52, B: 52, A: 255},
	cellLook: {R: 52, G: 190, B: 178, A: 255}, cellFlee: {R: 204, G: 40, B: 40, A: 255},
	cellShip: {R: 112, G: 118, B: 134, A: 255}, cellRobot: {R: 242, G: 122, B: 38, A: 255},
	cellRobot2:     {R: 242, G: 122, B: 38, A: 255},
	cellStoneGolem: {R: 150, G: 150, B: 164, A: 255}, cellStoneGolem2: {R: 150, G: 150, B: 164, A: 255},
	cellOreGolem: {R: 186, G: 116, B: 58, A: 255}, cellOreGolem2: {R: 186, G: 116, B: 58, A: 255},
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
		rl.DrawTexturePro(t.texture, rl.Rectangle{X: float32(cell * cellSize), Width: cellSize, Height: cellSize}, to, rl.Vector2{}, 0, tint)
		return
	}
	if cell >= cellSeed { // what stands on the ground lets it show through
		to = rl.Rectangle{X: x + size/4, Y: y + size/4, Width: size / 2, Height: size / 2}
	}
	rl.DrawRectangleRec(to, plain[cell])
}

func textureOf(png []byte) rl.Texture2D {
	image := rl.LoadImageFromMemory(".png", png, int32(len(png)))
	defer rl.UnloadImage(image)
	return rl.LoadTextureFromImage(image)
}
