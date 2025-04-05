package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type Chunk struct {
	Tiles [256]TileID
	Pos   ChunkPosition
}

func NewChunk(x, y int) Chunk {
	return Chunk{
		Tiles: [ChunkWidth * ChunkWidth]TileID{},
		Pos:   ChunkPosition{x, y},
	}
}

func (c *Chunk) Get(x, y int) TileID {
	return c.Tiles[ConvertToLocalChunk(x, y)]
}

func (c *Chunk) Set(x, y int, tile TileID) {
	c.Tiles[ConvertToLocalChunk(x, y)] = tile
}

func (c *Chunk) IndexGet(i ChunkRelativePosition) TileID {
	return c.Tiles[i]
}

func (c *Chunk) IndexSet(i ChunkRelativePosition, tile TileID) {
	c.Tiles[i] = tile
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
	return ts.tiles[x+y*ts.size.X]
}

func (ts TileSelection) Set(x, y int, tile TileID) {
	ts.tiles[x+y*ts.size.X] = tile
}

type ChunkTextureContainer map[ChunkPosition]*ebiten.Image

func (ctc ChunkTextureContainer) Cleanup(pos ChunkPosition) {
	texture := ctc[pos]
	texture.Deallocate()
	delete(ctc, pos)
}

func (ctc ChunkTextureContainer) Ensure(chunk *Chunk) {
	_, ok := ctc[chunk.Pos]
	if !ok {
		ctc[chunk.Pos] = ebiten.NewImage(TileSize*ChunkWidth, TileSize*ChunkWidth)
	}
}

func (ctc ChunkTextureContainer) Render(chunk *Chunk, dc *Game) {
	ctc.Ensure(chunk)
	texture := ctc[chunk.Pos]

	for i, tile := range &chunk.Tiles {
		lx, ly := i%ChunkWidth, i/ChunkWidth
		tileSprite := dc.Sprite.Tile(tile)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(lx*TileSize), float64(ly*TileSize))
		texture.DrawImage(tileSprite, op)
	}
}
