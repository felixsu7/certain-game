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

func (wm *WorldManager) Init(sm *SpriteManager) {
	for i := 0; i < 16; i++ {
		sm.RegisterTile(TileID(i+1), SpritesheetTiles, i, 0)
	}

	wm.gen.GenerateTiles(&wm.tiles)
	wm.gen.GenerateEntities(&wm.entities)
}

func (wm *WorldManager) Refresh() {
	wm.forceRedraw = true
}

func (wm *WorldManager) Update(dt float64, sm *StateManager) {
	wm.tiles.Update()
	wm.entities.Update(dt, sm)
}

func (wm *WorldManager) Draw(dm *DrawManager, sm *SpriteManager) {
	if wm.forceRedraw {
		wm.tiles.Refresh(dm, sm)
		wm.forceRedraw = false
	}
	wm.tiles.Draw(dm)
	wm.entities.Draw(dm, sm)
}
