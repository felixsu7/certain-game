package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type TileManager struct {
	storage      []TileID
	size         int
	width        int
	height       int
	xOffset      int
	yOffset      int
	tileSize     int
	tileData     map[TileID]TileData
	textureCache *ebiten.Image
}

func NewTileManager(mapRect Matrix2D, tileSize int) TileManager {
	xOffset := AbsInt(ClampInt(int(mapRect.x0), MaxNegativeInteger, 0))
	yOffset := AbsInt(ClampInt(int(mapRect.y0), MaxNegativeInteger, 0))
	width, height := int(mapRect.x1)+xOffset, int(mapRect.y1)+yOffset
	tm := TileManager{
		storage:  make([]TileID, width*height),
		size:     width * height,
		width:    width,
		height:   height,
		xOffset:  xOffset,
		yOffset:  yOffset,
		tileSize: tileSize,
		tileData: make(map[TileID]TileData),
	}
	return tm
}

func (tm *TileManager) RegisterTileData(id TileID, data TileData) {
	tm.tileData[id] = data
}

func (tm *TileManager) GetData(x, y int) TileData {
	tile := tm.Get(x, y)
	return tm.tileData[tile]
}

func (tm *TileManager) Refresh(dc *DrawingContext) {
	if tm.textureCache == nil || dc.draw.windowWidth != float64(tm.textureCache.Bounds().Dx()) || dc.draw.windowHeight != float64(tm.textureCache.Bounds().Dy()) {
		if tm.textureCache != nil {
			tm.textureCache.Deallocate()
		}
		tm.textureCache = ebiten.NewImage(int(dc.draw.windowWidth), int(dc.draw.windowHeight))
	}

	tm.remakeTexture(dc)
}

func (tm *TileManager) Index(x, y int) int {
	return (x + tm.xOffset) + ((y + tm.yOffset) * tm.width)
}

func (tm *TileManager) Set(tile TileID, x, y int) {
	tm.storage[tm.Index(x, y)] = tile
}

func (tm *TileManager) Get(x, y int) TileID {
	return tm.storage[tm.Index(x, y)]
}

func (tm *TileManager) GetRegion(topLeftX, topLeftY, width, height int) TileRegion {
	result := []TileID{}
	for y := topLeftY; y > topLeftY-height; y-- {
		for x := topLeftX; x < topLeftX+width; x++ {
			result = append(result, tm.Get(x, y))
		}
	}

	return TileRegion{
		topLeftX:    topLeftX,
		topLeftY:    topLeftY,
		bottomLeftX: topLeftX + width,
		bottomLeftY: topLeftY - height,
		tiles:       result,
	}
}

func (tm *TileManager) Fill(tile TileID, rect Matrix2D) {
	x0, x1, y0, y1 := rect.AsInts()

	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			tm.Set(tile, x, y)
		}
	}
}

func (tm *TileManager) Update() {
	// TODO tiles dont need to be updated for now
}

func (tm *TileManager) To2DIndex(i int) (x, y int) {
	return (i % tm.width) - tm.xOffset, (i / tm.width) - tm.yOffset
}

func (tm *TileManager) remakeTexture(dc *DrawingContext) {
	tm.textureCache.Clear()
	// TODO somehow instead of dc.draw.VisibleRegion(), use tm.textureCache sizes
	x0, x1, y0, y1 := dc.draw.VisibleRegion().AsFloats()

	tileSize := float64(tm.tileSize)

	discardedTiles := 0

	// TODO FIXME imagine 1000x1000 world....
	for i, tile := range tm.storage {
		if tile == TileZero {
			discardedTiles++

			continue
		}

		intTileX, intTileY := tm.To2DIndex(i)
		tileX, tileY := float64(intTileX)*dc.draw.cameraZoom, float64(intTileY)*dc.draw.cameraZoom

		if (tileX*(tileSize)+tileSize)/dc.draw.cameraZoom < x0-tileSize || (tileX*(tileSize))/dc.draw.cameraZoom > x1 || (tileY*(tileSize)+tileSize)/dc.draw.cameraZoom < y0-tileSize || (tileY*(tileSize))/dc.draw.cameraZoom > y1+tileSize {
			discardedTiles++

			continue
		}

		tileSprite := dc.sprites.Tile(tile)
		op := &ebiten.DrawImageOptions{}
		// TODO is this fine? lol
		op.GeoM.Scale(dc.draw.cameraZoom, dc.draw.cameraZoom)
		op.GeoM.Translate(dc.draw.windowWidth/2, dc.draw.windowHeight/2)
		op.GeoM.Translate(-dc.draw.cameraX*dc.draw.cameraZoom, dc.draw.cameraY*dc.draw.cameraZoom)
		op.GeoM.Translate(tileX*tileSize, -tileY*tileSize)
		tm.textureCache.DrawImage(tileSprite, op)
	}

	LastDiscardedTiles = discardedTiles
}

func (tm *TileManager) Draw(dc *DrawingContext) {
	op := &ebiten.DrawImageOptions{}
	// TODO FIXME we draw directly to the renderDest for now
	dc.draw.DirectlyDraw(tm.textureCache, op)
}
