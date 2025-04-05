package core

type WorldManager struct {
	// TODO pass this into the managers
	Tiles    TileManager
	Entities EntityManager
	Physics  PhysicsManager
}

func NewWorldManager() WorldManager {
	tm := NewTileManager()
	em := NewEntityManager()
	wm := WorldManager{
		Tiles:    tm,
		Entities: em,
		Physics:  NewPhysicsManager(),
	}

	return wm
}

func (wm *WorldManager) Update(g *Game) {
	wm.Tiles.Update(g)
	wm.Entities.Update(g)
}

func (wm *WorldManager) Draw(g *Game) {
	wm.Tiles.Draw(g)
	wm.Entities.Draw(g)
}
