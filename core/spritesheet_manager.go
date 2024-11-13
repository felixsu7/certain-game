package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type SpriteManager struct {
	spritesheets map[int]*Spritesheet
	tileSprites  map[int]*ebiten.Image
}

func NewSpriteManager() SpriteManager {
	return SpriteManager{
		spritesheets: make(map[int]*Spritesheet),
		tileSprites:  make(map[int]*ebiten.Image),
	}
}

func (sm *SpriteManager) Set(id int, s *Spritesheet) {
	sm.spritesheets[id] = s
}

func (sm *SpriteManager) Get(id int) *Spritesheet {
	return sm.spritesheets[id]
}

func (sm *SpriteManager) RegisterTile(kind, sID, x, y int) {
	sm.tileSprites[kind] = sm.spritesheets[sID].SpriteXY(x, y)
}

func (sm *SpriteManager) Tile(kind int) *ebiten.Image {
	return sm.tileSprites[kind]
}

/*
type Spriteable interface {
	Sprite(int) *ebiten.Image
}
*/
