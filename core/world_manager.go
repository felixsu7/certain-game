package core

type WorldManager struct {
	world_width  int
	world_height int
	tiles        TileManager
	entities     EntityManager
	gen          GenerationManager
}

func NewWorldManager(r Rect) WorldManager {
	t := NewTileManager(r, TILE_SIZE)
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
	// TODO: factor out the asset manager
	w.gen.GenerateTiles(&w.tiles, a)
	w.gen.GenerateEntities(&w.entities, a)
}

func (w *WorldManager) Update(t *TimeManager) {
	w.tiles.Update(t)
	w.entities.Update(t)
}

func (w WorldManager) Draw(window *WindowManager) {
	w.tiles.Draw(window)
	w.entities.Draw(window)
}
