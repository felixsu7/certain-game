package core

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
)

type TileManager struct {
	storage      []int
	size         int
	width        int
	height       int
	xOffset      int
	yOffset      int
	tileSize     int
	textureCache *ebiten.Image
}

func NewTileManager(mapRect Matrix2D, tileSize int) TileManager {
	xOffset := AbsInt(ClampInt(int(mapRect.x0), MaxNegativeInteger, 0))
	yOffset := AbsInt(ClampInt(int(mapRect.y0), MaxNegativeInteger, 0))
	width, height := int(mapRect.x1)+xOffset, int(mapRect.y1)+yOffset
	tm := TileManager{
		storage:  make([]int, width*height),
		size:     width * height,
		width:    width,
		height:   height,
		xOffset:  xOffset,
		yOffset:  yOffset,
		tileSize: tileSize,
	}
	return tm
}

func (tm *TileManager) Refresh(dm *DrawManager) {
	if tm.textureCache == nil || dm.windowWidth != float64(tm.textureCache.Bounds().Dx()) || dm.windowHeight != float64(tm.textureCache.Bounds().Dy()) {
		if tm.textureCache != nil {
			tm.textureCache.Deallocate()
		}
		tm.textureCache = ebiten.NewImage(int(dm.windowWidth), int(dm.windowHeight))
	}

	tm.remakeTexture(dm)
}

func (tm TileManager) Index(x, y int) int {
	return (x + tm.xOffset) + ((y + tm.yOffset) * tm.width)
}

func (tm TileManager) Set(tile, x, y int) {
	tm.storage[tm.Index(x, y)] = tile
}

func (tm TileManager) Get(x, y int) int {
	return tm.storage[tm.Index(x, y)]
}

func (tm TileManager) Fill(tile int, rect Matrix2D) {
	x0, x1, y0, y1 := rect.AsInts()
	fmt.Print(rect)

	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			tm.Set(tile, x, y)
		}
	}
}

func (tm *TileManager) Update() {
	// TODO
}

func (tm TileManager) To2DIndex(i int) (int, int) {
	return (i % tm.width) - tm.xOffset, (i / tm.width) - tm.yOffset
}

func (tm *TileManager) remakeTexture(dm *DrawManager) {
	tm.textureCache.Clear()
	// TODO somehow instead of dm.VisibleRegion(), use tm.textureCache sizes
	x0, x1, y0, y1 := dm.VisibleRegion().AsFloats()

	tileSize := float64(tm.tileSize)

	discardedTiles := 0

	// TODO FIXME imagine 1000x1000 world....
	for i, tile := range tm.storage {
		if tile == 0 {
			discardedTiles++
			continue
		}

		intTileX, intTileY := tm.To2DIndex(i)
		tileX, tileY := float64(intTileX)*dm.cameraZoom, float64(intTileY)*dm.cameraZoom

		if (tileX*(tileSize)+tileSize)/dm.cameraZoom < x0-tileSize || (tileX*(tileSize))/dm.cameraZoom > x1 || (tileY*(tileSize)+tileSize)/dm.cameraZoom < y0-tileSize || (tileY*(tileSize))/dm.cameraZoom > y1 {
			discardedTiles++
			continue
		}

		tileSprite := dm.sprites.Tile(tile)
		op := &ebiten.DrawImageOptions{}
		// TODO is this fine? lol
		op.GeoM.Scale(dm.cameraZoom, dm.cameraZoom)
		op.GeoM.Translate(dm.windowWidth/2, dm.windowHeight/2)
		op.GeoM.Translate(-dm.cameraX*dm.cameraZoom, -dm.cameraY*dm.cameraZoom)
		op.GeoM.Translate(tileX*tileSize, tileY*tileSize)
		tm.textureCache.DrawImage(tileSprite, op)
	}

	LastDiscardedTiles = discardedTiles
}

func (tm *TileManager) Draw(dm *DrawManager) {
	op := &ebiten.DrawImageOptions{}
	// TODO FIXME we draw directly to the renderDest for now
	dm.renderDest.DrawImage(tm.textureCache, op)
}
