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

func (c *Chunk) LocalTile(x, y int) TileID {
	return c.Tiles[ConvertToLocalChunk(x, y)]
}

func (c *Chunk) SetLocalTile(x, y int, tile TileID) {
	c.Tiles[ConvertToLocalChunk(x, y)] = tile
}

func (c *Chunk) SetLocalTileRelative(p ChunkRelativePosition, tile TileID) {
	c.Tiles[p] = tile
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

func (ts *TileSelection) LocalTile(x, y int) TileID {
	return ts.tiles[x+y*ts.size.X]
}

func (ts *TileSelection) SetLocalTile(x, y int, tile TileID) {
	ts.tiles[x+y*ts.size.X] = tile
}

type ChunkTextureContainer map[ChunkPosition]*ebiten.Image

func (ctc ChunkTextureContainer) Deallocate(pos ChunkPosition) {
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

func (ctc ChunkTextureContainer) Render(chunk *Chunk, g *Game) {
	ctc.Ensure(chunk)
	texture := ctc[chunk.Pos]

	for i, tile := range &chunk.Tiles {
		lx, ly := i%ChunkWidth, i/ChunkWidth
		tileSprite := g.Sprite.Tile(tile)
		/*ip := IntPosition{
			X: chunk.Pos.X*16+lx,

			Y: chunk.Pos.Y*16-ly,
		}*/
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(lx*TileSize), float64(ly*TileSize))
		texture.DrawImage(tileSprite, op)
		/*
			if box, ok :=PublicSolidTiles[ip]; ok{
				x := box.Center.X - box.Radius.X - float64(chunk.Pos.X*16)
				y := box.Center.Y + box.Radius.Y - float64(chunk.Pos.Y*16)
				w, h := box.Radius.X*2*16, box.Radius.Y*2*16
				vector.DrawFilledRect(texture, float32(x), float32(y), float32(w), float32(h), color.White, true)
			}*/

	}
}
