package core

const (
	ChunkWidth = 16
	ChunkSize  = ChunkWidth * ChunkWidth
)

type IntPosition struct {
	X int
	Y int
}

// ChunkPosition x+ and y+ goes from left and bottom to right and top respectively, the positions can be negative.
// Origin is at 0, 0  /  MaxUint16/2, MaxUint16/2
type ChunkPosition struct {
	X int
	Y int
}

// ChunkRelativePosition x+ and y+ goes from left and top to right and bottom respectively, the positions cannot be negative
// Used to index tiles in Chunk
// There's only 256 (16x16) tiles in a chunk so remember that.
type ChunkRelativePosition uint8

// Position Used by entities that isn't grid-locked
// The fractional part refers to the local space of tiles
type Position struct {
	X float64
	Y float64
}

func ConvertToLocalChunk(x, y int) ChunkRelativePosition {
	if x < 0 || y < 0 || x > 15 || y > 15 {
		Logger.Fatal("ConvertToLocalChunk", "(over/under)flowing local positions! (%d, %d)", x, y)
	}
	return ChunkRelativePosition(x + (y * ChunkWidth))
}

// TODO: This function is hella complicated, maybe refactor the whole system to not need this?
func ConvertToLocal(x, y int) (ChunkRelativePosition, ChunkPosition) {
	chunkPos := ChunkPosition{(x / ChunkWidth), (y / ChunkWidth)}

	// without this, block (-1, -1) will be in chunk (0,0) instead of chunk (-1, -1)
	if x&(ChunkWidth-1) < 0 {
		chunkPos.X -= 1
	}
	if y&(ChunkWidth-1) < 0 {
		chunkPos.Y -= 1
	}

	if x < 0 && x%ChunkWidth != 0 {
		chunkPos.X -= 1
	}
	if y > 0 && y%ChunkWidth != 0 {
		chunkPos.Y += 1
	}

	localPosX := x & (ChunkWidth - 1)
	localPosY := y & (ChunkWidth - 1)

	if localPosY%ChunkWidth > 0 {
		localPosY = ChunkWidth - localPosY
	}

	return ChunkRelativePosition(localPosX + localPosY*ChunkWidth), chunkPos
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
	return GeneralDirection(DefaultPRNG.IntRanged(1, 4))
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
