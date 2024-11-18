package core

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

type SpriteManager struct {
	assets       *AssetManager
	spritesheets map[SpritesheetID]*Spritesheet
	tileSprites  map[TileID]*ebiten.Image
}

func NewSpriteManager(am *AssetManager) SpriteManager {
	return SpriteManager{
		assets:       am,
		spritesheets: make(map[SpritesheetID]*Spritesheet),
		tileSprites:  make(map[TileID]*ebiten.Image),
	}
}

func (sm *SpriteManager) Set(id SpritesheetID, s *Spritesheet) {
	sm.spritesheets[id] = s
}

func (sm *SpriteManager) Get(id SpritesheetID) *Spritesheet {
	spritesheet, ok := sm.spritesheets[id]
	if !ok {
		log.Fatalf("spritesheet %X does not exist!", id)
	}
	return spritesheet
}

func (sm *SpriteManager) LoadSimpleSpritesheet(name string, id SpritesheetID, spriteSize int) *Spritesheet {
	source := sm.assets.Image(name)
	if source == nil {
		log.Fatalf("image %s does not exist!", name)
	}
	spritesheet := &Spritesheet{
		source:       source,
		spriteWidth:  spriteSize,
		spriteHeight: spriteSize,
	}
	sm.Set(id, spritesheet)
	return sm.Get(id)
}

func (sm *SpriteManager) RegisterTile(kind TileID, sID SpritesheetID, x, y int) {
	// TODO FIXME remove SpriteXY
	sm.tileSprites[kind] = sm.spritesheets[sID].Sprite(x, y)
}

func (sm *SpriteManager) Tile(kind TileID) *ebiten.Image {
	sprite, ok := sm.tileSprites[kind]
	if !ok {
		log.Printf("tile kind %X doesn't have a sprite!", kind)
	}
	return sprite
}

/*
type Spriteable interface {
	Sprite(int) *ebiten.Image
}
*/
