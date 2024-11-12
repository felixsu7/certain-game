package core

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
)

type TileManager struct {
	storage       []int
	size          int
	width         int
	height        int
	x_offset      int
	y_offset      int
	tile_size     int
	texture_cache *ebiten.Image
	sprites       *SpriteManager
}

func NewTileManager(rect Matrix2D, tile_size int) TileManager {
	x_offset := AbsInt(ClampInt(int(rect.x0), MAX_NEGATIVE_INTEGER, 0))
	y_offset := AbsInt(ClampInt(int(rect.y0), MAX_NEGATIVE_INTEGER, 0))
	width, height := int(rect.x1)+x_offset, int(rect.y1)+y_offset
	t := TileManager{
		storage:   make([]int, width*height),
		size:      width * height,
		width:     width,
		height:    height,
		x_offset:  x_offset,
		y_offset:  y_offset,
		tile_size: tile_size,
	}
	return t
}

func (t *TileManager) Refresh(w *WindowManager) {
	/* TODO: make the culling system better
	   visible_region.x += visible_region.x
	   visible_region.y += visible_region.y
	   visible_region.w += visible_region.w
	   visible_region.h += visible_region.h
	*/
	if t.texture_cache == nil || w.window_width != float64(t.texture_cache.Bounds().Dx()) || w.window_height != float64(t.texture_cache.Bounds().Dy()) {
		if t.texture_cache != nil {
			t.texture_cache.Deallocate()
		}
		t.texture_cache = ebiten.NewImage(int(w.window_width), int(w.window_height))
	}

	t.remakeTexture(w)
}

func (t TileManager) Index(x, y int) int {
	return (x + t.x_offset) + ((y + t.y_offset) * t.width)
}

func (t *TileManager) Set(tile, x, y int) {
	if x+t.x_offset > t.width && y+t.y_offset > t.height {
		return
	}
	// TODO FIXME the right side of the expression is a quick hack
	t.storage[t.Index(x, y)] = tile
}

func (t *TileManager) Get(x, y int) int {
	if x+t.x_offset > t.width && y+t.y_offset > t.height {
		return -1
	}
	return t.storage[t.Index(x, y)]
}

func (t *TileManager) Fill(tile int, rect Matrix2D) {
	x0, x1, y0, y1 := rect.AsInts()
	fmt.Print(rect)

	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			t.Set(tile, x, y)
		}
	}
}

func (t *TileManager) Update(g *Game) {
	/* TODO
	for _, tile := range t.storage {
		tile.Update(g)
	}
	*/
}

func (t TileManager) To2DIndex(i int) (int, int) {
	return (i % t.width) - t.x_offset, (i / t.width) - t.y_offset
}

func (t *TileManager) remakeTexture(w *WindowManager) {
	t.texture_cache.Clear()
	x0, x1, y0, y1 := w.VisibleRegion().AsFloats()

	tile_size := float64(t.tile_size)

	discarded := 0

	// TODO imagine 1000x1000 world....
	for i, tile := range t.storage {
		if tile == 0 {
			discarded++
			continue
		}

		int_tile_x, int_tile_y := t.To2DIndex(i)
		tile_x, tile_y := float64(int_tile_x)*w.camera_zoom, float64(int_tile_y)*w.camera_zoom

		if (tile_x*(tile_size)+tile_size)/w.camera_zoom < x0-tile_size || (tile_x*(tile_size))/w.camera_zoom > x1 || (tile_y*(tile_size)+tile_size)/w.camera_zoom < y0-tile_size || (tile_y*(tile_size))/w.camera_zoom > y1 {
			discarded++
			continue
		}

		tile_sprite := w.sprites.Tile(tile)
		op := &ebiten.DrawImageOptions{}
		// wrong lol
		//		op.GeoM.Translate(float64((int_tile_x+t.x_offset)*t.tile_size), float64((int_tile_y+t.y_offset)*t.tile_size))

		// TODO is this fine? lol
		op.GeoM.Scale(w.camera_zoom, w.camera_zoom)
		op.GeoM.Translate(w.window_width/2, w.window_height/2)
		op.GeoM.Translate(-w.camera_x*w.camera_zoom, -w.camera_y*w.camera_zoom)
		op.GeoM.Translate(tile_x*tile_size, tile_y*tile_size)
		t.texture_cache.DrawImage(tile_sprite, op)
	}

	//fmt.Println("Discarded %d tiles out of %d", discarded, t.size)
	last_discarded = discarded
}

func (t *TileManager) Draw(w *WindowManager) {
	op := &ebiten.DrawImageOptions{}
	// TODO we draw directly to the renderDest for now
	w.renderDest.DrawImage(t.texture_cache, op)
}
