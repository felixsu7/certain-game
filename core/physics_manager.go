package core

import "math"

const (
	DefaultFriction = 10.0
)

type PhysicsManager struct {
}

func NewPhysicsManager() PhysicsManager {
	return PhysicsManager{}
}

func (pm *PhysicsManager) UpdateEntity(e *Entity, uc *UpdatingContext) {
	_, tileData := uc.EntityCurrentTile(e)
	entityAABB := uc.entities.AABB(e, uc)

	if tileData.friction == 0.0 {
		tileData.friction = DefaultFriction
	}

	deltaX := e.velocity.x * uc.delta
	deltaY := e.velocity.y * uc.delta

	e.velocity.x = DecayToZero(e.velocity.x, tileData.friction*uc.delta)
	e.velocity.y = DecayToZero(e.velocity.y, tileData.friction*uc.delta)

	intPosX, intPosY := int(math.Floor(e.pos.x+deltaX)), int(math.Floor(e.pos.y+deltaY))

	tileRegion := uc.tiles.Select(NewTileSelection(intPosX-1, intPosY+1, 3, 3))

	solidTiles := make([]bool, 9)

	for i := 0; i < 9; i++ {
		solidTiles[i] = uc.tiles.tileData[tileRegion.tiles[i]].solid
	}

	offset := Vector2D{
		math.Floor(e.pos.x + deltaX),
		math.Floor(e.pos.y + deltaY),
	}

	tileAABBs := SolidTilesIntoAABBs(solidTiles, 3, offset)

	collided := false
	for _, tile := range tileAABBs {
		collided = tile.Intersect(entityAABB)
	}

	if !(collided) {
		e.pos.x += deltaX
		e.pos.y += deltaY

		e.velocity.x = ClampFloat(e.velocity.x, -e.speed/tileData.friction, e.speed/tileData.friction)
		e.velocity.y = ClampFloat(e.velocity.y, -e.speed/tileData.friction, e.speed/tileData.friction)

	} else {
		e.velocity.x = 0
		e.velocity.y = 0
	}
}
