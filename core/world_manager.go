package core

type WorldManager struct {
	// TODO pass this into the managers
	Tiles    TileManager
	Entities EntityManager
	Gen      GenerationManager
	Physics  PhysicsManager
}

func NewWorldManager() WorldManager {
	tm := NewTileManager()
	em := NewEntityManager()
	wm := WorldManager{
		Tiles:    tm,
		Entities: em,
		Gen:      NewGenerationManager(),
		Physics:  NewPhysicsManager(),
	}

	return wm
}

func (wm *WorldManager) Init(rm *RandomManager) {
}

func (wm *WorldManager) Refresh() {
}

func (wm *WorldManager) Update(uc *Game) {
	wm.Tiles.Update()
	wm.Entities.Update(uc)
}

func (wm *WorldManager) Draw(dc *Game) {
	wm.Tiles.Draw(dc)
	wm.Entities.Draw(dc)
}
