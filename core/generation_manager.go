package core

import (
	"math/rand/v2"
)

type GenerationManager struct {
	perlin Perlin
}

func NewGenerationManager() GenerationManager {
	return GenerationManager{
		perlin: *NewPerlin(2, 2, 8, rand.Int64()),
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
	playerSpritesheet1 := &Spritesheet{
		spriteWidth:  TileSize,
		spriteHeight: TileSize,
		source:       am.Image(TestEntitiesSpritesheetPath),
	}

	player1 := &Entity{
		posX:        0,
		spritesheet: playerSpritesheet1,
		state:       EntityState{},
		speed:       1,
	}
	em.Add(player1)

	playerSpritesheet2 := &Spritesheet{
		spriteWidth:  TileSize,
		spriteHeight: TileSize,
		xOffset:      16 * 3 * 1,
		source:       am.Image(TestEntitiesSpritesheetPath),
	}

	player2 := &Entity{
		posX:        -1,
		spritesheet: playerSpritesheet2,
		state:       EntityState{},
		speed:       2,
	}

	em.Add(player2)

	playerSpritesheet3 := &Spritesheet{
		spriteWidth:  TileSize,
		spriteHeight: TileSize,
		xOffset:      16 * 3 * 2,
		source:       am.Image(TestEntitiesSpritesheetPath),
	}

	player3 := &Entity{
		posY:        1,
		spritesheet: playerSpritesheet3,
		state:       EntityState{},
		speed:       3,
	}

	em.Add(player3)

	playerSpritesheet4 := &Spritesheet{
		spriteWidth:  TileSize,
		spriteHeight: TileSize,
		xOffset:      16 * 3 * 3,
		source:       am.Image(TestEntitiesSpritesheetPath),
	}

	player4 := &Entity{
		posX:        -1,
		posY:        1,
		spritesheet: playerSpritesheet4,
		state:       EntityState{},
		speed:       4,
	}

	em.Add(player4)

}
