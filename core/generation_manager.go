package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type GenerationManager struct {
	perlin Perlin
}

func NewGenerationManager(seed int) GenerationManager {
	return GenerationManager{
		perlin: *NewPerlin(2, 2, 8, int64(seed)),
	}
}

func (gm *GenerationManager) RandomTile(x, y int) int {
	v := ((gm.perlin.Noise2D(float64(x)/10, float64(y)/10) + 1) / 2) * 8
	return int(v)
}

func (gm *GenerationManager) GenerateTiles(tm *TileManager, am *AssetManager) {
	for i := range tm.storage {
		tileX, tileY := tm.To2DIndex(i)
		tm.Set(gm.RandomTile(tileX, tileY), tileX, tileY)
	}
}

func (gm *GenerationManager) GenerateEntities(em *EntityManager, am *AssetManager) {
	playerSpritesheetSource := am.Image(TestEntitiesSpritesheetPath)
	// TODO helper functions for new entities
	playerSpritesheet1 := helperMakePlayerSpritesheet(playerSpritesheetSource, 0)
	player1 := em.helperMakePlayer(&playerSpritesheet1, 1, 50)
	em.Add(&player1)

	playerSpritesheet2 := helperMakePlayerSpritesheet(playerSpritesheetSource, 1)
	player2 := em.helperMakePlayer(&playerSpritesheet2, 2, 50)
	em.Add(&player2)

	playerSpritesheet3 := helperMakePlayerSpritesheet(playerSpritesheetSource, 2)
	player3 := em.helperMakePlayer(&playerSpritesheet3, 3, 50)
	em.Add(&player3)

	playerSpritesheet4 := helperMakePlayerSpritesheet(playerSpritesheetSource, 3)
	player4 := em.helperMakePlayer(&playerSpritesheet4, 4, 50)
	em.Add(&player4)

	// FIXME the 1 here is the kind
	em.SetBehaviorFunc(1, func(e *Entity, dt float64, sm *StateManager) {
		if e.state.walking != 0 {
			e.state.walking += 1.25 * e.speed
		}
	})
	em.SetBehaviorFunc(2, BasicNPCBehavior)

	em.SetSpriteFunc(1, DefaultPlayerSpriteFunc)
	em.SetSpriteFunc(2, DefaultNPCSpriteFunc)
}

// TODO FIXME not here
func helperMakePlayerSpritesheet(source *ebiten.Image, kind int) Spritesheet {
	return Spritesheet{
		spriteWidth:  TileSize,
		spriteHeight: TileSize,
		xOffset:      16 * 3 * kind,
		source:       source,
	}
}

// TODO FIXME not here
func helperMakeNPCEntity(spritesheet *Spritesheet, posX, posY float64) Entity {
	return Entity{
		posX:               posX,
		posY:               posY,
		kind:               2,
		spritesheet:        spritesheet,
		state:              EntityState{},
		speed:              float64(DEFAULT_PRNG.IntRanged(0, 20)) / 10,
		speedLimit:         10,
		friction:           100,
		hasDefaultBehavior: true,
	}
}

// TODO FIXME not here
func (em *EntityManager) helperMakePlayer(spritesheet *Spritesheet, speed, friction float64) Entity {
	return Entity{
		posX:               float64(em.counter),
		posY:               float64(em.counter),
		kind:               1,
		spritesheet:        spritesheet,
		state:              EntityState{},
		speed:              speed,
		speedLimit:         5,
		friction:           friction,
		hasDefaultBehavior: true,
	}
}
