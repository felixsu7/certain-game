package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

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

func (c *Chunk) SetLocalTileRelative(pos ChunkRelativePosition, tile TileID) {
	c.Tiles[pos] = tile
}

type ChunkContainer map[ChunkPosition]Chunk

func NewChunkContainer() ChunkContainer {
	return make(ChunkContainer)
}

type TileSelection struct {
	tiles     []TileID
	upperLeft IntPosition
	size      IntPosition
}

func NewTileSelection(topLeftX, topLeftY, sizeX, sizeY int) TileSelection {
	return TileSelection{
		tiles:     make([]TileID, sizeX*sizeY),
		upperLeft: IntPosition{topLeftX, topLeftY},
		size:      IntPosition{sizeX, sizeY},
	}
}

func (ts *TileSelection) LocalTile(localX, localY int) TileID {
	return ts.tiles[localX+localY*ts.size.X]
}

func (ts *TileSelection) SetLocalTile(localX, localY int, tile TileID) {
	ts.tiles[localX+localY*ts.size.X] = tile
}

type ChunkTextureContainer map[ChunkPosition]*ebiten.Image

func (ctc ChunkTextureContainer) Deallocate(chunkPos ChunkPosition) {
	texture := ctc[chunkPos]
	texture.Deallocate()
	delete(ctc, chunkPos)
}

func (ctc ChunkTextureContainer) Ensure(chunkPos ChunkPosition) {
	_, ok := ctc[chunkPos]
	if !ok {
		ctc[chunkPos] = ebiten.NewImage(TileSize*ChunkWidth, TileSize*ChunkWidth)
	}
}

func (ctc ChunkTextureContainer) Render(chunk *Chunk, g *Game) {
	ctc.Ensure(chunk.Pos)
	texture := ctc[chunk.Pos]

	for i, tile := range chunk.Tiles {
		lx, ly := i%ChunkWidth, i/ChunkWidth
		tileSprite := g.Sprite.Tile(tile)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(lx*TileSize), float64(ly*TileSize))
		texture.DrawImage(tileSprite, op)
	}
}
