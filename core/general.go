package core

import "github.com/hajimehoshi/ebiten/v2"

type DrawContext struct {
	draw    *DrawManager
	sprites *SpriteManager
	random  *RandomManager
	time    *TimeManager
}

type UpdateContext struct {
	state    *StateManager
	time     *TimeManager
	physics  *PhysicsManager
	world    *WorldManager
	entities *EntityManager
	tiles    *TileManager
	random   *RandomManager
	delta    float64
}

func InferUpdateContext(sm *StateManager, delta float64) UpdateContext {
	return UpdateContext{
		state:    sm,
		random:   sm.random,
		time:     sm.world.physics.time,
		physics:  &sm.world.physics,
		world:    &sm.world,
		entities: &sm.world.entities,
		tiles:    &sm.world.tiles,
		delta:    delta,
	}
}

type EntityDrawDescriber struct {
	source *ebiten.Image
	posX   float64
	posY   float64
}
