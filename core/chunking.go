package core

type Chunk struct {
	Tiles *[256]TileID
	Pos   ChunkPosition
}

func NewChunk() Chunk {
	return Chunk{
		Tiles: &[256]TileID{},
	}
}

func (c *Chunk) LocalTile(localX, localY int) TileID {
	return c.Tiles[localX+localY*ChunkWidth]
}

func (c *Chunk) SetLocalTile(localX, localY int, tile TileID) {
	c.Tiles[localX+localY*ChunkWidth] = tile
}
