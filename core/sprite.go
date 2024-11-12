package core

import (
	"github.com/hajimehoshi/ebiten/v2"
	"image"
)

type SpriteManager struct {
	spritesheets map[int]*Spritesheet
	tile_sprites map[int]*ebiten.Image
}

func NewSpriteManager() SpriteManager {
	return SpriteManager{
		spritesheets: make(map[int]*Spritesheet),
		tile_sprites: make(map[int]*ebiten.Image),
	}
}

func (sm *SpriteManager) Set(id int, spritesheet *Spritesheet) {
	sm.spritesheets[id] = spritesheet
}

func (sm *SpriteManager) Get(id int) *Spritesheet {
	return sm.spritesheets[id]
}

func (sm *SpriteManager) RegisterTile(kind, spritesheet_id, x, y int) {
	sm.tile_sprites[kind] = sm.spritesheets[spritesheet_id].SpriteXY(x, y)
}

func (sm *SpriteManager) Tile(kind int) *ebiten.Image {
	return sm.tile_sprites[kind]
}

/*
type Spriteable interface {
	Sprite(int) *ebiten.Image
}
*/

type Spritesheet struct {
	sprite_width  int
	sprite_height int
	offset_x      int
	offset_y      int
	image         *ebiten.Image
}

/*
func (s Spritesheet) Sprite(variant int) *ebiten.Image {
	variant_offset := s.sprite_width * variant
	x0, y0, x1, y1 := s.offset_x+variant_offset, s.offset_y, s.sprite_width+s.offset_x+variant_offset, s.sprite_height+s.offset_y
	return s.image.SubImage(image.Rect(x0, y0, x1, y1)).(*ebiten.Image)
}
*/

func (s Spritesheet) SpriteXY(x, y int) *ebiten.Image {
	variant_offset_x := s.sprite_width * x
	variant_offset_y := s.sprite_height * y
	x0, y0, x1, y1 := s.offset_x+variant_offset_x, s.offset_y+variant_offset_y, s.sprite_width+s.offset_x+variant_offset_x, s.sprite_height+s.offset_y+variant_offset_y
	return s.image.SubImage(image.Rect(x0, y0, x1, y1)).(*ebiten.Image)
}
