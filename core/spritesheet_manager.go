package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type SpritesheetID uint64
type TileID uint64

const (
	SpritesheetTiles SpritesheetID = 1001
	SpritesheetHuman SpritesheetID = 2001
)

type SpriteManager struct {
	spritesheets map[SpritesheetID]*Spritesheet
	tileSprites  map[TileID]*ebiten.Image
}

func NewSpriteManager() SpriteManager {
	return SpriteManager{
		spritesheets: make(map[SpritesheetID]*Spritesheet),
		tileSprites:  make(map[TileID]*ebiten.Image),
	}
}

func (sm *SpriteManager) Set(id SpritesheetID, s *Spritesheet) {
	sm.spritesheets[id] = s
}

func (sm *SpriteManager) Get(id SpritesheetID) *Spritesheet {
	return sm.spritesheets[id]
}

func (sm *SpriteManager) RegisterTile(kind TileID, sID SpritesheetID, x, y int) {
	// TODO FIXME remove SpriteXY
	sm.tileSprites[kind] = sm.spritesheets[sID].SpriteXY(x, y)
}

func (sm *SpriteManager) Tile(kind TileID) *ebiten.Image {
	return sm.tileSprites[kind]
}

/*
type Spriteable interface {
	Sprite(int) *ebiten.Image
}
*/
