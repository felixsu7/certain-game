package core

const (
	ChunkWidth       = 16
	ChunkSize        = ChunkWidth * ChunkWidth
	MaxWorldSize     = 65536
	WorldCenter      = MaxWorldSize / 2
	WorldCenterChunk = WorldCenter / ChunkWidth

	TileHeight = 16
	TileWidth  = TileHeight * 2
)

type UintPosition struct {
	X uint
	Y uint
}

type (
	ChunkPosition         UintPosition
	ChunkRelativePosition uint8
	Position              Vector2D
)

func WorldToScreen(v Vector2D) Vector2D {
	return Vector2D{(v.X - v.Y) * TileWidth / 2, (v.X + v.Y) * TileHeight / 2}
}

func ScreenToWorld(v Vector2D) Vector2D {
	return Vector2D{v.X/TileWidth + v.Y/TileHeight, v.Y/TileHeight - v.X/TileWidth}
}

/*
func ConvertToChunkRelativePosition(x, y int) ChunkRelativePosition {
	if x < 0 || y < 0 || x > 15 || y > 15 {
		Logger.Fatal("ConvertToLocalChunk", "(over/under)flowing local positions! (%d, %d)", x, y)
	}
	return ChunkRelativePosition(x + (y * ChunkWidth))
}
*/

// TODO: This function is hella complicated, maybe refactor the whole system to not need this?
func LocalAndChunkPos(tileX, tileY uint) (ChunkRelativePosition, ChunkPosition) {
	chunkPos := ChunkPosition{(tileX / ChunkWidth), (tileY / ChunkWidth)}
	relativeX, relativeY := tileX%ChunkWidth, tileY%ChunkWidth
	return ChunkRelativePosition(relativeX + relativeY*ChunkWidth), chunkPos
	//
	// // without this, block (-1, -1) will be in chunk (0,0) instead of chunk (-1, -1)
	// if tileX&(ChunkWidth-1) < 0 {
	// 	chunkPos.X -= 1
	// }
	//
	// if tileY&(ChunkWidth-1) < 0 {
	// 	chunkPos.Y -= 1
	// }
	//
	// if tileX < 0 && tileX%ChunkWidth != 0 {
	// 	chunkPos.X -= 1
	// }
	//
	// if tileY > 0 && tileY%ChunkWidth != 0 {
	// 	chunkPos.Y += 1
	// }
	//
	// localPosX := tileX & (ChunkWidth - 1)
	// localPosY := tileY & (ChunkWidth - 1)
	//
	// if localPosY%ChunkWidth > 0 {
	// 	localPosY = ChunkWidth - localPosY
	// }
	//
	// return ChunkRelativePosition(localPosX + localPosY*ChunkWidth), chunkPos //nolint:gosec
}

type GeneralDirection uint

const (
	GeneralDirectionNone  GeneralDirection = 0
	GeneralDirectionDown  GeneralDirection = 1
	GeneralDirectionLeft  GeneralDirection = 2
	GeneralDirectionUp    GeneralDirection = 3
	GeneralDirectionRight GeneralDirection = 4
)

func RandomGeneralDirection() GeneralDirection {
	return GeneralDirection(DefaultPRNG.IntRanged(1, 4)) //nolint:gosec
}

func InferDirection(v Vector2D) GeneralDirection {
	v = v.Normalize()
	if v.X > v.Y {
		if v.X > 0 {
			return GeneralDirectionRight
		}

		if v.X < 0 {
			return GeneralDirectionLeft
		}
	}

	if v.Y > v.X {
		if v.Y > 0 {
			return GeneralDirectionUp
		}

		if v.Y < 0 {
			return GeneralDirectionDown
		}
	}

	return GeneralDirectionNone
}
