package core

type WorldManager struct {
	world_width  int
	world_height int
	tiles        TileManager
	entities     EntityManager
}

func NewWorldManager(width, height int) WorldManager {
	w := WorldManager{
		world_width:  width,
		world_height: height,
		tiles:        NewTileManager(width, height),
		entities:     NewEntityManager(),
	}

	return w
}

func (w *WorldManager) Update(t *TimeManager) {
	w.tiles.Update(t)
	w.entities.Update(t)
}

func (w WorldManager) Draw(window *WindowManager) {
	w.tiles.Draw(window)
	w.entities.Draw(window)
}
