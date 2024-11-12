package core

import "fmt"

type WorldManager struct {
	world_width  int
	world_height int
	tiles        TileManager
	entities     EntityManager
	gen          GenerationManager
	first_draw   bool // TODO goofy ahh hack
}

func NewWorldManager(rect Matrix2D, sm *SpriteManager) WorldManager {
	t := NewTileManager(rect, TILE_SIZE)
	t.sprites = sm
	w := WorldManager{
		world_width:  t.width,
		world_height: t.height,
		tiles:        t,
		entities:     NewEntityManager(),
		gen:          NewGenerationManager(),
		first_draw:   true,
	}

	return w
}

func (w *WorldManager) Init(a *AssetManager, window *WindowManager) {
	// TODO better way of handling this (especially TEST_TILESET)
	tile_spritesheet := &Spritesheet{
		sprite_width:  TILE_SIZE,
		sprite_height: TILE_SIZE,
		image:         a.Image(TEST_TILESET),
	}

	window.sprites.Set(0, tile_spritesheet)

	for i := 0; i < 16; i++ {
		window.sprites.RegisterTile(i+1, 0, i, 0)
	}

	w.gen.GenerateTiles(&w.tiles, a)
	w.gen.GenerateEntities(&w.entities, a)
}

func (w *WorldManager) Update(g *Game) {
	w.tiles.Update(g)
	w.entities.Update(g)
}

func (w *WorldManager) Draw(window *WindowManager) {
	if w.first_draw {
		w.tiles.Refresh(window)
		fmt.Println("first drawing!1")
		w.first_draw = false
	}
	w.tiles.Draw(window)
	w.entities.Draw(window)
}
