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

func (sm *SpriteManager) SetSpritesheet(id SpritesheetID, s *Spritesheet) {
	sm.spritesheets[id] = s
}

func (sm *SpriteManager) Spritesheet(id SpritesheetID) *Spritesheet {
	spritesheet, ok := sm.spritesheets[id]
	if !ok {
		Logger.Fatal("SpriteManager", "spritesheet %X does not exist!", id)
	}

	return spritesheet
}

func (sm *SpriteManager) LoadSimpleSpritesheet(
	am *AssetManager,
	name string,
	id SpritesheetID,
	spriteSize int,
) *Spritesheet {
	source := am.Image(name)
	if source == nil {
		Logger.Fatal("SpriteManager", "image %s does not exist!", name)
	}

	spritesheet := &Spritesheet{
		source:       source,
		spriteWidth:  spriteSize,
		spriteHeight: spriteSize,
	}
	sm.SetSpritesheet(id, spritesheet)

	return sm.Spritesheet(id)
}

func (sm *SpriteManager) RegisterTile(kind TileID, sID SpritesheetID, x, y int) {
	sm.tileSprites[kind] = sm.spritesheets[sID].Sprite(x, y)
}

func (sm *SpriteManager) Tile(kind TileID) *ebiten.Image {
	sprite, ok := sm.tileSprites[kind]
	if !ok {
		Logger.Fatal("SpriteManager", "tile kind %X doesn't have a sprite!", kind)
	}

	return sprite
}

/*
type Spriteable interface {
	Sprite(int) *ebiten.Image
}
*/
