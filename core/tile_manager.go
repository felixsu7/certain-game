package core

import (
	"math"
)

var renderedChunks = 0

// TileID First 16 bits is the misc data, middle 8 is the tileset, last 8 is the tile itself, you apply the mask first then shift it

type TileID uint32

const TileZero = 0x0000_00_00

const (
	TileIDTSetMask  TileID = 0x0000_FF_00
	TileIDTileMask  TileID = 0x0000_00_FF
	TileIDTMiscMask TileID = 0xFFFF_00_00

	TileIDSetShift  int = 8
	TileIDTileShift int = 0
	TileIDMiscShift int = 16

	TileIDSetMain TileID = 0x0000_01_00
)

type TileData struct {
	Friction float64
	Solid    bool
}

type TileManager struct {
	container     ChunkContainer
	TileData      map[TileID]TileData
	chunkTextures ChunkTextureContainer
	dirtyTextures Set[ChunkPosition]
}

func NewTileManager() TileManager {
	tm := TileManager{
		container:     NewChunkContainer(),
		chunkTextures: make(ChunkTextureContainer),
		TileData:      make(map[TileID]TileData),
		dirtyTextures: NewSet[ChunkPosition](),
	}
	return tm
}

func (tm *TileManager) ChunkGet(x, y int) *Chunk {
	chunk, ok := tm.container[ChunkPosition{x, y}]
	if ok {
		return &chunk
	}
	return nil
}

func (tm *TileManager) ChunkSet(x, y int, chunk *Chunk) {
	tm.container[ChunkPosition{x, y}] = *chunk
	tm.dirtyTextures.Add(ChunkPosition{x, y})
}

func (tm *TileManager) Get(x, y int) TileID {
	l, c := ConvertToLocal(x, y)

	chunk := tm.ChunkGet(c.X, c.Y)
	if chunk == nil {
		// log.Printf("WARNING: TileManager attempted to Get() on {%d, %d}", x, y)
		return TileZero
	}
	return chunk.Tiles[l]
}

func (tm *TileManager) Set(x, y int, tile TileID) {
	l, c := ConvertToLocal(x, y)

	chunk := tm.ChunkGet(c.X, c.Y)
	if chunk == nil {
		//	log.Printf("WARNING: TileManager attempted to Set() on {%d, %d}", x, y)
		return
	}
	chunk.Tiles[l] = tile

	// Without this, changes won't be actually applied
	// TODO FIXME Check other instances of setting tiles to existing chunks.
	tm.ChunkSet(c.X, c.Y, chunk)
	tm.dirtyTextures.Add(ChunkPosition{c.X, c.Y})
}

func (tm *TileManager) Select(selection TileSelection) TileSelection {
	upperLeft, size := selection.upperLeft, selection.size
	result := []TileID{}
	for y := upperLeft.Y; y > upperLeft.Y-size.Y; y-- {
		for x := upperLeft.X; x < upperLeft.X+size.X; x++ {
			result = append(result, tm.Get(x, y))
		}
	}

	return TileSelection{
		tiles:     result,
		upperLeft: upperLeft,
		size:      size,
	}
}

func (tm *TileManager) Paste(selection TileSelection) {
	for y := selection.upperLeft.Y; y > selection.upperLeft.Y-selection.size.Y; y-- {
		for x := selection.upperLeft.X; x < selection.upperLeft.X+selection.size.X; x++ {
			lx, ly := x-selection.upperLeft.X, y-selection.upperLeft.Y
			tm.Set(x, y, selection.LocalTile(lx, ly))
		}
	}
}

func (tm *TileManager) Fill(selection TileSelection, tile TileID) {
	for i := range selection.tiles {
		selection.tiles[i] = tile
	}

	tm.Paste(selection)
}

func (tm *TileManager) Refresh(g *Game) {
	/*
		for pos := range tm.chunkTextures {
			tm.chunkTextures.Render(tm.ChunkGet(pos.X, pos.Y), g)
		}
	*/
}

func (tm *TileManager) Update(g *Game) {
	// TODO tiles dont need to be updated for now
}

func (tm *TileManager) Draw(g *Game) {
	renderedChunks = 0
	x0, x1, y0, y1 := g.Graphics.VisibleRegion().AsFloats()

	visibleX0 := int(math.Floor(x0 / float64(ChunkWidth*TileSize)))
	visibleX1 := int((x1 / float64(ChunkWidth*TileSize)))

	visibleY0 := int((y0 / float64(ChunkWidth*TileSize)))
	visibleY1 := int(math.Ceil(y1 / float64(ChunkWidth*TileSize)))

	for x := visibleX0; x <= visibleX1; x++ {
		for y := visibleY0; y <= visibleY1; y++ {
			chunk := tm.ChunkGet(x, y)
			if chunk == nil {
				continue
			}
			if tm.dirtyTextures.Contains(ChunkPosition{x, y}) {
				tm.chunkTextures.Render(chunk, g)
				tm.dirtyTextures.Remove(ChunkPosition{x, y})
				renderedChunks++
			}
			texture := tm.chunkTextures[chunk.Pos]

			g.Graphics.Draw(g.screen, texture, float64(x*ChunkWidth*TileSize), float64(y*ChunkWidth*TileSize))
		}
	}
}
