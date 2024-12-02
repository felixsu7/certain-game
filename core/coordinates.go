package core

import (
	"log"
)

const ChunkWidth = 16
const ChunkSize = ChunkWidth * ChunkWidth

type IntPosition struct {
	x int
	y int
}

// ChunkPosition x+ and y+ goes from left and bottom to right and top respectively, the positions can be negative.
// Origin is at 0, 0  /  MaxUint16/2, MaxUint16/2
type ChunkPosition struct {
	x int
	y int
}

// ChunkRelativePosition x+ and y+ goes from left and top to right and bottom respectively, the positions cannot be negative
// Used to index tiles in Chunk
// There's only 256 (16x16) tiles in a chunk so remember that.
type ChunkRelativePosition uint8

// Position Used by entities that isn't grid-locked
// The fractional part refers to the local space of tiles
type Position struct {
	x float64
	y float64
}

func ConvertToLocalChunk(x, y int) ChunkRelativePosition {
	if x < 0 || y < 0 || x > 15 || y > 15 {
		log.Fatalf("(over/under)flowing local positions! (%d, %d)", x, y)
	}
	return ChunkRelativePosition(x + (y * ChunkWidth))
}

func ConvertToLocal(x, y int) (ChunkRelativePosition, ChunkPosition) {
	chunkPos := ChunkPosition{(x / ChunkWidth), (y / ChunkWidth)}

	// without this, block (-1, -1) will be in chunk (0,0) instead of chunk (-1, -1)
	if x&(ChunkWidth-1) < 0 {
		chunkPos.x -= 1
	}
	if y&(ChunkWidth-1) < 0 {
		chunkPos.y -= 1
	}

	if x < 0 && x%ChunkWidth != 0 {
		chunkPos.x -= 1
	}
	if y > 0 && y%ChunkWidth != 0 {
		chunkPos.y += 1
	}

	localPosX := x & (ChunkWidth - 1)
	localPosY := y & (ChunkWidth - 1)

	if localPosY%ChunkWidth > 0 {
		localPosY = ChunkWidth - localPosY
	}

	return ChunkRelativePosition(localPosX + localPosY*ChunkWidth), chunkPos
}
