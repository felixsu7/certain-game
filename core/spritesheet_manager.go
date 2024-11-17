package core

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

type SpritesheetID uint64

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
		log.Fatalf("spritesheet %d does not exist!", id)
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
