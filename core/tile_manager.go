package core

type TileManager struct {
	container     ChunkContainer
	tileData      map[TileID]TileData
	chunkTextures ChunkTextureContainer
	dirtyTexture  map[ChunkPosition]bool
}

func NewTileManager() TileManager {
	tm := TileManager{
		container:     NewChunkContainer(),
		chunkTextures: make(ChunkTextureContainer),
		tileData:      make(map[TileID]TileData),
		dirtyTexture:  make(map[ChunkPosition]bool),
	}
	return tm
}

func (tm TileManager) ChunkGet(x, y int) *Chunk {
	chunk := tm.container[ChunkPosition{x, y}]

	return &chunk
}

func (tm TileManager) ChunkSet(x, y int, chunk *Chunk) {
	tm.container[ChunkPosition{x, y}] = *chunk
	tm.dirtyTexture[ChunkPosition{x, y}] = true
}

func (tm TileManager) Get(x, y int) TileID {
	l, c := ConvertToLocal(x, y)

	return tm.ChunkGet(c.x, c.y).IndexGet(l)
}

func (tm TileManager) Set(x, y int, tile TileID) {
	l, c := ConvertToLocal(x, y)

	tm.ChunkGet(c.x, c.y).IndexSet(l, tile)
	tm.dirtyTexture[ChunkPosition{c.x, c.y}] = true
}

func (tm *TileManager) Select(selection TileSelection) TileSelection {
	upperLeft, size := selection.upperLeft, selection.size
	result := []TileID{}
	for y := upperLeft.y; y > upperLeft.y-size.y; y-- {
		for x := upperLeft.x; x < upperLeft.x+size.x; x++ {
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
	for y := selection.upperLeft.y; y > selection.upperLeft.y-selection.size.y; y-- {
		for x := selection.upperLeft.x; x < selection.upperLeft.x+selection.size.x; x++ {
			lx, ly := x-selection.upperLeft.x, y-selection.upperLeft.y
			tm.Set(x, y, selection.Get(lx, ly))
		}
	}

}

func (tm *TileManager) Fill(selection TileSelection, tile TileID) {
	for i := range selection.tiles {
		selection.tiles[i] = tile
	}

	tm.Paste(selection)
}

func (tm *TileManager) Update() {
	// TODO tiles dont need to be updated for now
}

func (tm *TileManager) Draw(dc *DrawingContext) {
	//x0, x1, y0, y1 := dc.draw.VisibleRegion().AsFloats()

	visibleX0 := -2 //int(math.Ceil(x0 / float64(ChunkWidth*TileSize)))
	visibleY0 := 2  //int(math.Ceil(y0 / float64(ChunkWidth*TileSize)))
	visibleX1 := 2  //int(math.Ceil(x1 / float64(ChunkWidth*TileSize)))
	visibleY1 := -2 //int(math.Ceil(y1 / float64(ChunkWidth*TileSize)))
	/*
		topLeftChunk := tm.container.ChunkGet(visibleX0, visibleY0)
		topLeftPixelX, topLeftPixelY := float64(topLeftChunk.pos.x*(ChunkWidthHeight*TileSize)), float64(topLeftChunk.pos.y*(ChunkWidthHeight*TileSize))
	*/
	//log.Println(visibleX0, visibleY0, visibleX1, visibleY1)
	for y := visibleY0; y >= visibleY1; y-- {
		for x := visibleX0; x <= visibleX1; x++ {
			chunk := tm.ChunkGet(x, y)
			if tm.dirtyTexture[ChunkPosition{x, y}] {
				tm.chunkTextures.Render(chunk, dc)
				tm.dirtyTexture[ChunkPosition{x, y}] = false
			}
			texture := tm.chunkTextures[chunk.pos]

			dc.draw.Draw(texture, float64(x*ChunkWidth*TileSize), float64(y*ChunkWidth*TileSize))

		}
	}
}
