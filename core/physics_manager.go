package core

import "math"

const (
	DefaultFriction = 10.0
)

type PhysicsManager struct{}

func NewPhysicsManager() PhysicsManager {
	return PhysicsManager{}
}

func (g *Game) EntityCurrentTile(e *Entity) (TileID, TileData) {
	tile := g.World.Tiles.Get(int(math.Round(e.Pos.X)), int(math.Round(e.Pos.Y)))
	return tile, g.World.Tiles.TileData[tile]
}

func (pm *PhysicsManager) UpdateEntity(e *Entity, g *Game) {
	_, tileData := g.EntityCurrentTile(e)
	entityAABB := g.World.Entities.BoundingBox(e, g)

	if tileData.Friction == 0.0 {
		tileData.Friction = DefaultFriction
	}

	deltaX := e.Vel.X * g.Delta
	deltaY := e.Vel.Y * g.Delta

	allowedX, allowedY := Collide(&g.World.Tiles, entityAABB,
		deltaX,
		deltaY,
		func(ci []CollisionInfo, f1, f2 float64) {
		},
	)

	e.Vel.X = DecayToZero(e.Vel.X, tileData.Friction*g.Delta)
	e.Vel.Y = DecayToZero(e.Vel.Y, tileData.Friction*g.Delta)

	if !(allowedX == 0 && allowedY == 0) {
		e.Pos.X += allowedX
		e.Pos.Y += allowedY

		e.Vel.X = ClampFloat(e.Vel.X, -e.Speed/tileData.Friction, e.Speed/tileData.Friction)
		e.Vel.Y = ClampFloat(e.Vel.Y, -e.Speed/tileData.Friction, e.Speed/tileData.Friction)

	}
}
