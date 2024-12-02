package core

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// DrawingContext Contains fields that are useful in a drawing context
type DrawingContext struct {
	draw    *DrawManager
	sprites *SpriteManager
	random  *RandomManager
	time    *TimeManager
	state   *StateManager
}

// EntityDrawDescriber Describes how an entity should be drawn, might turned into a generic struct
type EntityDrawDescriber struct {
	source *ebiten.Image
	posX   float64
	posY   float64
}

// UpdatingContext Contains fields that are useful in a updating content
type UpdatingContext struct {
	state    *StateManager
	physics  *PhysicsManager
	world    *WorldManager
	entities *EntityManager
	tiles    *TileManager
	random   *RandomManager
	delta    float64
}

func (uc *UpdatingContext) EntityCurrentTile(e *Entity) (TileID, TileData) {
	tile := uc.tiles.Get(int(math.Round(e.pos.x)), int(math.Round(e.pos.y)))
	return tile, uc.tiles.tileData[tile]
}

func InferUpdateContext(sm *StateManager, delta float64) UpdatingContext {
	return UpdatingContext{
		state:    sm,
		random:   sm.random,
		physics:  &sm.world.physics,
		world:    &sm.world,
		entities: &sm.world.entities,
		tiles:    &sm.world.tiles,
		delta:    delta,
	}
}
