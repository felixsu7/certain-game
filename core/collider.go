package core

/*
import (
	"math"
)

// CollisionInfo stores information about a collision with a tile
type CollisionInfo struct {
	TileCoords [2]int // X,Y coordinates of the tile in the tilemap
	Normal     [2]int // Normal vector of the collision (-1/0/1)
}

// CollisionCallback is called when collisions occur, receiving collision info and final movement
type CollisionCallback func([]CollisionInfo, float64, float64)

// Collide checks for collisions when moving a rectangle and returns the allowed movement
func Collide(tm *TileManager, rect Rect, moveX, moveY float64, onCollide CollisionCallback) (float64, float64) {
	collisions := []CollisionInfo{}

	if moveX == 0 && moveY == 0 {
		// Static collision test
		playerTop := int(math.Floor(rect.TopLeft.Y))
		playerBottom := int(math.Ceil((rect.BottomRight.Y))) - 1
		playerLeft := int(math.Floor(rect.TopLeft.X))
		playerRight := int(math.Ceil((rect.BottomRight.X))) + 1

		minPenetration := math.MaxFloat64
		var resolveX, resolveY float64

		for y := playerTop; y <= playerBottom; y++ {
			if y < 0 || y >= ChunkWidth {
				continue
			}
			for x := playerLeft; x <= playerRight; x++ {
				if x < 0 || x >= ChunkWidth {
					continue
				}
				if tm.TileData[tm.Get(x, y)].Solid {
					// Calculate overlap on each axis
					tileLeft := float64(x)
					tileTop := float64(y)

					overlapX := min(rect.BottomRight.X-tileLeft, tileLeft-rect.TopLeft.X)
					overlapY := min(rect.BottomRight.Y-tileTop, tileTop-rect.TopLeft.Y)

					// Choose smallest penetration
					if overlapX < overlapY && overlapX < minPenetration {
						minPenetration = overlapX
						if rect.BottomRight.X/2 < tileLeft/2 {
							resolveX = -overlapX
							resolveY = 0
						} else {
							resolveX = overlapX
							resolveY = 0
						}
					} else if overlapY < minPenetration {
						minPenetration = overlapY
						if rect.BottomRight.Y/2 < tileTop/2 {
							resolveX = 0
							resolveY = -overlapY
						} else {
							resolveX = 0
							resolveY = overlapY
						}
					}

					collisions = append(collisions, CollisionInfo{
						TileCoords: [2]int{x, y},
						Normal:     [2]int{int(math.Copysign(1, -resolveX)), int(math.Copysign(1, -resolveY))},
					})
				}
			}
		}

		return resolveX, resolveY
	}

	col := CollisionInfo{}

	if math.Abs(moveX) > math.Abs(moveY) {
		if moveX != 0 {
			moveX, col = collideX(tm, rect, moveX)
		}
		if moveY != 0 {
			moveY, col = collideY(tm, rect, moveY)
		}
	} else {
		if moveY != 0 {
			moveY, col = collideY(tm, rect, moveY)
		}
		if moveX != 0 {
			moveX, col = collideX(tm, rect, moveX)
		}
	}
	if onCollide != nil {
		collisions = append(collisions, col)
		onCollide(collisions, moveX, moveY)
	}
	return moveX, moveY
}

// collideX checks for collisions along the X axis and returns the allowed X movement
func collideX(tm *TileManager, rect Rect, moveX float64) (float64, CollisionInfo) {
	checkLimit := max(1, int(math.Ceil(math.Abs(moveX))))
	collisions := CollisionInfo{}

	playerTop := int(math.Ceil(rect.TopLeft.Y))
	playerBottom := int(math.Ceil((rect.BottomRight.Y)))

	if moveX > 0 {
		startX := int(math.Floor((rect.TopLeft.X)))
		endX := startX + checkLimit

		for y := playerTop; y >= playerBottom; y-- {
			for x := startX; x <= endX; x++ {
				if tm.TileData[tm.Get(x, y)].Solid {
					tileLeft := float64(x)
					collision := tileLeft - (rect.BottomRight.X)
					if collision <= moveX {

						moveX = collision
						collisions = CollisionInfo{
							TileCoords: [2]int{x, y},
							Normal:     [2]int{-1, 0},
						}
					}
				}
			}
		}
	}

	if moveX < 0 {
		endX := int(math.Floor(rect.TopLeft.X))
		startX := endX - checkLimit

		for y := playerTop; y >= playerBottom; y-- {
			for x := startX; x <= endX; x++ {
				if tm.TileData[tm.Get(x, y)].Solid {
					tileRight := float64((x + 1))
					collision := tileRight - rect.TopLeft.X

					if collision >= moveX {
						moveX = collision
						collisions = CollisionInfo{
							TileCoords: [2]int{x, y},
							Normal:     [2]int{1, 0},
						}
					}
				}
			}
		}
	}

	return moveX, collisions
}

// CollideY checks for collisions along the Y axis and returns the allowed Y movement
func collideY(tm *TileManager, rect Rect, moveY float64) (float64, CollisionInfo) {
	checkLimit := max(1, int(math.Ceil(math.Abs(moveY))))
	collisions := CollisionInfo{}

	playerLeft := int(math.Ceil(rect.TopLeft.X))
	playerRight := int(math.Ceil((rect.BottomRight.X)))

	if moveY > 0 {
		startY := int(math.Floor((rect.TopLeft.Y)))
		endY := startY + checkLimit

		for x := playerLeft; x <= playerRight; x++ {
			for y := startY; y <= endY; y++ {
				if tm.TileData[tm.Get(x, y)].Solid {
					tileTop := float64(y)
					collision := tileTop - (rect.BottomRight.Y)
					if collision <= moveY {

						moveY = collision
						collisions = CollisionInfo{
							TileCoords: [2]int{x, y},
							Normal:     [2]int{0, -1},
						}
					}
				}
			}
		}
	}

	if moveY < 0 {
		endY := int(math.Floor(rect.TopLeft.Y))
		startY := endY - checkLimit

		for x := playerLeft; x <= playerRight; x++ {
			for y := startY; y >= endY; y-- {
				if tm.TileData[tm.Get(x, y)].Solid {
					tileTop := float64(y)
					collision := tileTop - rect.TopLeft.Y
					if collision >= moveY {
						moveY = collision
						collisions = CollisionInfo{
							TileCoords: [2]int{x, y},
							Normal:     [2]int{0, 1},
						}
					}
				}
			}
		}
	}

	return moveY, collisions
}
*/
