package core

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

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
	container     map[ChunkPosition]Chunk
	TileData      map[TileID]TileData
	chunkTextures map[ChunkPosition]*ebiten.Image
	dirtyTextures Set[ChunkPosition]
}

func NewTileManager() TileManager {
	tm := TileManager{
		container:     make(map[ChunkPosition]Chunk),
		chunkTextures: make(map[ChunkPosition]*ebiten.Image),
		TileData:      make(map[TileID]TileData),
		dirtyTextures: make(Set[ChunkPosition]),
	}

	return tm
}

func (tm *TileManager) Chunk(chunkX, chunkY uint) *Chunk {
	chunk, ok := tm.container[ChunkPosition{chunkX, chunkY}]
	if ok {
		return &chunk
	}

	return nil
}

func (tm *TileManager) SetChunk(chunkX, chunkY uint, chunk *Chunk) {
	chunk.Pos = ChunkPosition{chunkX, chunkY}
	tm.container[ChunkPosition{chunkX, chunkY}] = *chunk
	tm.dirtyTextures.Add(ChunkPosition{chunkX, chunkY})
}

func (tm *TileManager) Get(tileX, tileY uint) TileID {
	l, c := LocalAndChunkPos(tileX, tileY)

	chunk := tm.Chunk(c.X, c.Y)
	if chunk == nil {
		// log.Printf("WARNING: TileManager attempted to Get() on {%d, %d}", x, y)
		return TileZero
	}

	return chunk.Tiles[l]
}

func (tm *TileManager) Set(tileX, tileY uint, tile TileID) {
	l, c := LocalAndChunkPos(tileX, tileY)

	chunk := tm.Chunk(c.X, c.Y)
	if chunk == nil {
		//	log.Printf("WARNING: TileManager attempted to Set() on {%d, %d}", x, y)
		return
	}

	chunk.Tiles[l] = tile

	tm.dirtyTextures.Add(ChunkPosition{c.X, c.Y})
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
	x0, x1, y0, y1 := g.Graphics.VisibleRegion().AsFloats()

	visibleX0 := uint(math.Floor(x0 / float64(ChunkWidth*TileSize)))
	visibleX1 := uint((x1 / float64(ChunkWidth*TileSize)))

	visibleY0 := uint((y0 / float64(ChunkWidth*TileSize)))
	visibleY1 := uint(math.Ceil(y1 / float64(ChunkWidth*TileSize)))

	for x := visibleX0; x <= visibleX1; x++ {
		for y := visibleY0; y <= visibleY1; y++ {
			chunk := tm.Chunk(x, y)
			if chunk == nil {
				continue
			}

			if tm.dirtyTextures.Contains(ChunkPosition{x, y}) {
				tm.RenderChunk(chunk, g)
				tm.dirtyTextures.Remove(ChunkPosition{x, y})
			}

			texture := tm.chunkTextures[chunk.Pos]

			g.Graphics.Draw(
				g.Screen,
				texture,
				float64(x*ChunkWidth*TileSize),
				float64(y*ChunkWidth*TileSize),
			)
		}
	}
}

func (tm *TileManager) DeallocateChunk(chunkPos ChunkPosition) {
	texture := tm.chunkTextures[chunkPos]
	texture.Deallocate()
	delete(tm.chunkTextures, chunkPos)
}

func (tm *TileManager) EnsureChunk(chunkPos ChunkPosition) {
	_, ok := tm.chunkTextures[chunkPos]
	if !ok {
		tm.chunkTextures[chunkPos] = ebiten.NewImage(TileSize*ChunkWidth, TileSize*ChunkWidth)
	}
}

func (tm *TileManager) RenderChunk(chunk *Chunk, g *Game) {
	tm.EnsureChunk(chunk.Pos)
	texture := tm.chunkTextures[chunk.Pos]

	for i, tile := range chunk.Tiles {
		tileSprite := g.Sprite.Tile(tile)
		if tileSprite == nil {
			continue
		}
		lx, ly := i%ChunkWidth, i/ChunkWidth
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(lx*TileSize), float64(ly*TileSize))
		texture.DrawImage(tileSprite, op)
	}
}
