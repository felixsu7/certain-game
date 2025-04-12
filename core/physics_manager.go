package core

import (
	"math"
)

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

func RelevantTiles(pos Vector2D, delta Vector2D) (IntPosition, IntPosition) {
	rect := Rect{
		TopLeft: pos, BottomRight: pos.Add(delta),
	}

	// Corrects point positions.
	if rect.TopLeft.X > rect.BottomRight.X || rect.TopLeft.Y < rect.BottomRight.Y {
		rect = Rect{
			TopLeft:     rect.BottomRight,
			BottomRight: rect.TopLeft,
		}
	}

	rect.TopLeft.X = BiCeil(rect.TopLeft.X) - 1
	rect.TopLeft.Y = BiCeil(rect.TopLeft.Y) + 1
	rect.BottomRight.X = BiCeil(rect.BottomRight.X)
	rect.BottomRight.Y = BiCeil(rect.BottomRight.Y)

	upperLeft := IntPosition{
		X: int(rect.TopLeft.X),
		Y: int(rect.TopLeft.Y),
	}
	size := IntPosition{
		// TODO FIXME: hacky fix
		X: ClampInt(int(rect.BottomRight.X-rect.TopLeft.X), 3, MaxPositiveInteger),
		Y: ClampInt(int(rect.BottomRight.Y-rect.TopLeft.Y), 3, MaxPositiveInteger),
	}

	return upperLeft, size
}

func (pm *PhysicsManager) UpdateEntity(e *Entity, g *Game) {
	// g.Debug.Expose("e's prevel", e.Vel)
	_, tileData := g.EntityCurrentTile(e)
	entityAABB := g.World.Entities.BoundingBox(e, g)

	if tileData.Friction == 0.0 {
		tileData.Friction = DefaultFriction
	}

	deltaX := e.Vel.X * g.Delta
	deltaY := e.Vel.Y * g.Delta

	topLeft, size := RelevantTiles(e.Pos, Vector2D{X: deltaX, Y: deltaY})
	// g.Debug.Info("physics", "tl: %#v, size: %#v, dx: %f, dy: %f", topLeft, size, deltaX, deltaY)

	solidTilesAABBs := []AABB{}

	for x := topLeft.X; x <= topLeft.X+size.X; x++ {
		for y := topLeft.Y; y >= topLeft.Y-size.Y; y-- {
			tile := g.World.Tiles.Get(x, y)
			//		g.Debug.Info("tile", "%d: %d, %d", tile, x, y)
			solid := g.World.Tiles.TileData[tile].Solid
			if solid {
				//			g.Debug.Info("solid", "%d, %d", x, y)
				aabb := AABB{
					Center: Vector2D{
						X: float64(x) + 0.5, Y: float64(y) - 0.5,
					},
					Radius: Vector2D{X: 0.5, Y: 0.5},
				}
				solidTilesAABBs = append(solidTilesAABBs, aabb)
			}
		}
	}

	sweepInfo := entityAABB.SweepInto(solidTilesAABBs, Vector2D{X: deltaX, Y: deltaY})

	e.Vel.X = ClampFloat(e.Vel.X, -e.Speed/tileData.Friction, e.Speed/tileData.Friction)
	e.Vel.Y = ClampFloat(e.Vel.Y, -e.Speed/tileData.Friction, e.Speed/tileData.Friction)

	e.Vel.X = DecayToZero(e.Vel.X, tileData.Friction*g.Delta)
	e.Vel.Y = DecayToZero(e.Vel.Y, tileData.Friction*g.Delta)
	e.Pos.X += deltaX
	e.Pos.Y += deltaY

	e.Pos = e.Pos.Add(sweepInfo.Hit.Delta)

	if !sweepInfo.Hit.HasHit {
	} else {
		e.Vel.X = 0
		e.Vel.Y = 0
	}
}
