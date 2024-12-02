package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type Chunk struct {
	tiles [256]TileID
	pos   ChunkPosition
}

func NewChunk(x, y int) Chunk {
	return Chunk{
		tiles: [ChunkWidth * ChunkWidth]TileID{},
		pos:   ChunkPosition{x, y},
	}
}

func (c *Chunk) Get(x, y int) TileID {
	return c.tiles[ConvertToLocalChunk(x, y)]
}

func (c *Chunk) Set(x, y int, tile TileID) {
	c.tiles[ConvertToLocalChunk(x, y)] = tile
}

func (c *Chunk) IndexGet(i ChunkRelativePosition) TileID {
	return c.tiles[i]
}

func (c *Chunk) IndexSet(i ChunkRelativePosition, tile TileID) {
	c.tiles[i] = tile
}

type ChunkContainer map[ChunkPosition]Chunk

func NewChunkContainer() ChunkContainer {
	cc := make(ChunkContainer)
	return cc
}

type TileSelection struct {
	tiles     []TileID
	upperLeft IntPosition
	size      IntPosition
}

func NewTileSelection(upperLeftX, upperLeftY, sizeX, sizeY int) TileSelection {
	return TileSelection{
		tiles:     make([]TileID, sizeX*sizeY),
		upperLeft: IntPosition{upperLeftX, upperLeftY},
		size:      IntPosition{sizeX, sizeY},
	}
}

func (ts TileSelection) Get(x, y int) TileID {
	return ts.tiles[x+y*ts.size.x]
}

func (ts TileSelection) Set(x, y int, tile TileID) {
	ts.tiles[x+y*ts.size.x] = tile
}

type ChunkTextureContainer map[ChunkPosition]*ebiten.Image

func (ctc ChunkTextureContainer) Cleanup(pos ChunkPosition) {
	texture := ctc[pos]
	texture.Deallocate()
	delete(ctc, pos)
}

func (ctc ChunkTextureContainer) Ensure(chunk *Chunk) {
	_, ok := ctc[chunk.pos]
	if !ok {
		ctc[chunk.pos] = ebiten.NewImage(TileSize*ChunkWidth, TileSize*ChunkWidth)
	}
}

func (ctc ChunkTextureContainer) Render(chunk *Chunk, dc *DrawingContext) {
	ctc.Ensure(chunk)
	texture := ctc[chunk.pos]

	for i, tile := range &chunk.tiles {
		lx, ly := i%ChunkWidth, i/ChunkWidth
		tileSprite := dc.sprites.Tile(tile)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(lx*TileSize), float64(ly*TileSize))
		texture.DrawImage(tileSprite, op)
	}
}
