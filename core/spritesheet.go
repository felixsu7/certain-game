package core

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

type Spritesheet struct {
	spriteWidth  int
	spriteHeight int
	xOffset      int
	yOffset      int
	source       *ebiten.Image
}

type Sprite struct {
	spritesheetID uint64
	spriteX       int
	spriteY       int
}

/*
func (s Spritesheet) Sprite(variant int) *ebiten.Image {
	variant_offset := s.sprite_width * variant
	x0, y0, x1, y1 := s.offset_x+variant_offset, s.offset_y, s.sprite_width+s.offset_x+variant_offset, s.sprite_height+s.offset_y
	return s.image.SubImage(image.Rect(x0, y0, x1, y1)).(*ebiten.Image)
}
*/

func (s Spritesheet) SpriteXY(x, y int) *ebiten.Image {
	xOffset := s.spriteWidth * x
	yOffset := s.spriteHeight * y
	x0, y0, x1, y1 := s.xOffset+xOffset, s.yOffset+yOffset, s.spriteWidth+s.xOffset+xOffset, s.spriteHeight+s.yOffset+yOffset
	return s.source.SubImage(image.Rect(x0, y0, x1, y1)).(*ebiten.Image)
}
