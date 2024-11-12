package core

import "math/rand/v2"

type GenerationManager struct {
}

func NewGenerationManager() GenerationManager {
	return GenerationManager{}
}

func (g *GenerationManager) RandomTile(x, y int) int {
	return rand.IntN(7) + 1
}

func (g *GenerationManager) GenerateTiles(t *TileManager, a *AssetManager) {
	for i, _ := range t.storage {
		tile_x, tile_y := t.To2DIndex(i)
		t.Set(g.RandomTile(tile_x, tile_y), tile_x, tile_y)
	}
}

func (g *GenerationManager) GenerateEntities(e *EntityManager, a *AssetManager) {
	player1_spritesheet := &Spritesheet{
		sprite_width:  TILE_SIZE,
		sprite_height: TILE_SIZE,
		image:         a.Image(TEST_CHARACTER_SPRITESHEET),
	}

	player1 := &Entity{
		x:           0,
		spritesheet: player1_spritesheet,
		state:       EntityState{},
		speed:       0.05,
	}
	e.Add(player1)

	player2_spritesheet := &Spritesheet{
		sprite_width:  TILE_SIZE,
		sprite_height: TILE_SIZE,
		offset_x:      16 * 3 * 1,
		image:         a.Image(TEST_CHARACTER_SPRITESHEET),
	}

	player2 := &Entity{
		x:           16,
		spritesheet: player2_spritesheet,
		state:       EntityState{},
		speed:       0.10,
	}

	e.Add(player2)

	player3_spritesheet := &Spritesheet{
		sprite_width:  TILE_SIZE,
		sprite_height: TILE_SIZE,
		offset_x:      16 * 3 * 2,
		image:         a.Image(TEST_CHARACTER_SPRITESHEET),
	}

	player3 := &Entity{
		x:           32,
		spritesheet: player3_spritesheet,
		state:       EntityState{},
		speed:       0.25,
	}

	e.Add(player3)

	player4_spritesheet := &Spritesheet{
		sprite_width:  TILE_SIZE,
		sprite_height: TILE_SIZE,
		offset_x:      16 * 3 * 3,
		image:         a.Image(TEST_CHARACTER_SPRITESHEET),
	}

	player4 := &Entity{
		x:           48,
		spritesheet: player4_spritesheet,
		state:       EntityState{},
		speed:       0.5,
	}

	e.Add(player4)

}
