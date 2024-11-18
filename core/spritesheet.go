package core

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// SpritesheetID First 4 bits is the major spritesheet kind (is it for entities, tiles, etc) and the last 12 is the spritesheet itself, you apply the mask first then shift it

type SpritesheetID uint16

const (
	SpritesheetTiles SpritesheetID = 0x1_001
	SpritesheetHuman SpritesheetID = 0x2_001
)

type Spritesheet struct {
	spriteWidth  int
	spriteHeight int
	xOffset      int
	yOffset      int
	source       *ebiten.Image
}

func (s Spritesheet) Sprite(x, y int) *ebiten.Image {
	xOffset := s.spriteWidth * x
	yOffset := s.spriteHeight * y
	x0, y0, x1, y1 := s.xOffset+xOffset, s.yOffset+yOffset, s.spriteWidth+s.xOffset+xOffset, s.spriteHeight+s.yOffset+yOffset
	return s.source.SubImage(image.Rect(x0, y0, x1, y1)).(*ebiten.Image)
}
