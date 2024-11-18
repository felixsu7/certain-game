package core

type WorldManager struct {
	// TODO replace fixed size values with chunking
	worldWidth  int
	worldHeight int
	// TODO pass this into the managers
	coordScale  float64
	tiles       TileManager
	entities    EntityManager
	gen         GenerationManager
	physics     PhysicsManager
	forceRedraw bool // TODO goofy ahh hack
}

func NewWorldManager(mapRect Matrix2D, tileSize int) WorldManager {
	tm := NewTileManager(mapRect, tileSize)
	em := NewEntityManager()
	em.coordScale = float64(tileSize)
	wm := WorldManager{
		worldWidth:  tm.width,
		worldHeight: tm.height,
		tiles:       tm,
		entities:    em,
		gen:         NewGenerationManager(DefaultPRNG.IntRanged(0, MaxPositiveInteger)),
		physics:     NewPhysicsManager(),
		forceRedraw: true,
		coordScale:  float64(tileSize),
	}

	return wm
}

func (wm *WorldManager) Init() {
	wm.gen.GenerateTiles(&wm.tiles)
	wm.gen.GenerateEntities(&wm.entities)
}

func (wm *WorldManager) Refresh() {
	wm.forceRedraw = true
}

func (wm *WorldManager) Update(uc *UpdatingContext) {
	wm.tiles.Update()
	wm.entities.Update(uc)
}

func (wm *WorldManager) Draw(dc *DrawingContext) {
	if wm.forceRedraw {
		wm.tiles.Refresh(dc)
		wm.forceRedraw = false
	}
	wm.tiles.Draw(dc)
	wm.entities.Draw(dc)
}
