package core

type GenerationManager struct {
}

func NewGenerationManager() GenerationManager {
	return GenerationManager{}
}

func (g *GenerationManager) GenerateTiles(t *TileManager, a *AssetManager) {
	tiles_spritesheet := &Spritesheet{
		sprite_width:  TILE_SIZE,
		sprite_height: TILE_SIZE,
		image:         a.PNG(TEST_TILESET),
	}
	for i, _ := range t.storage {
		tile_x, tile_y := t.To2DIndex(i)
		t.Set(&Tile{
			sprites:   tiles_spritesheet,
			variant_x: 1,
			variant_y: 0,
		}, tile_x, tile_y)
	}
}

func (g *GenerationManager) GenerateEntities(e *EntityManager, a *AssetManager) {
	player1_spritesheet := &Spritesheet{
		sprite_width:  TILE_SIZE,
		sprite_height: TILE_SIZE,
		image:         a.PNG(TEST_CHARACTER_SPRITESHEET),
	}

	player1 := NewEntity(0, 0, player1_spritesheet)
	e.Add(&player1)

	player2_spritesheet := &Spritesheet{
		sprite_width:  TILE_SIZE,
		sprite_height: TILE_SIZE,
		offset_x:      16 * 3 * 1,
		image:         a.PNG(TEST_CHARACTER_SPRITESHEET),
	}

	player2 := NewEntity(16, 0, player2_spritesheet)
	e.Add(&player2)

	player3_spritesheet := &Spritesheet{
		sprite_width:  TILE_SIZE,
		sprite_height: TILE_SIZE,
		offset_x:      16 * 3 * 2,
		image:         a.PNG(TEST_CHARACTER_SPRITESHEET),
	}

	player3 := NewEntity(32, 0, player3_spritesheet)
	e.Add(&player3)

	player4_spritesheet := &Spritesheet{
		sprite_width:  TILE_SIZE,
		sprite_height: TILE_SIZE,
		offset_x:      16 * 3 * 3,
		image:         a.PNG(TEST_CHARACTER_SPRITESHEET),
	}

	player4 := NewEntity(48, 0, player4_spritesheet)
	e.Add(&player4)

}
