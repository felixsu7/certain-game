package core

type WorldManager struct {
	world_width  int
	world_height int
	tiles        TileManager
	entities     EntityManager
	gen          GenerationManager
}

func NewWorldManager(rect Matrix2D) WorldManager {
	t := NewTileManager(rect, TILE_SIZE)
	w := WorldManager{
		world_width:  t.width,
		world_height: t.height,
		tiles:        t,
		entities:     NewEntityManager(),
		gen:          NewGenerationManager(),
	}

	return w
}

func (w *WorldManager) Init(a *AssetManager) {
	// TODO better way of handling this (especially TEST_TILESET)
	tile_set := &Spritesheet{
		sprite_width:  TILE_SIZE,
		sprite_height: TILE_SIZE,
		image:         a.Image(TEST_TILESET),
	}
	w.tiles.RegisterTile(1, tile_set)

	w.gen.GenerateTiles(&w.tiles, a)
	w.gen.GenerateEntities(&w.entities, a)
}

func (w *WorldManager) Update(g *Game) {
	w.tiles.Update(g)
	w.entities.Update(g)
}

func (w *WorldManager) Draw(window *WindowManager) {
	if window.first_draw {
		w.tiles.remakeTexture(window)
	}
	w.tiles.Draw(window)
	w.entities.Draw(window)
}
