package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

const MAX_NEGATIVE_INTEGER = -(2 ^ 31 - 1)

var DIRTY = true // TODO FIXME

type TileManager struct {
	storage       []*Tile
	size          int
	width         int
	height        int
	x_offset      int
	y_offset      int
	tile_size     int
	dirty         bool
	texture_cache *ebiten.Image
}

func NewTileManager(r Rect, tile_size int) TileManager {
	x_offset := IntAbs(IntClamp(int(r.x), MAX_NEGATIVE_INTEGER, 0))
	y_offset := IntAbs(IntClamp(int(r.y), MAX_NEGATIVE_INTEGER, 0))
	width, height := int(r.w)+x_offset, int(r.h)+y_offset
	t := TileManager{
		storage:   make([]*Tile, width*height),
		size:      width * height,
		width:     width,
		height:    height,
		x_offset:  x_offset,
		y_offset:  y_offset,
		tile_size: tile_size,
		dirty:     true,
	}
	return t
}

func (t *TileManager) Refresh(w *WindowManager) {
	visible_region := w.VisibleRegion()
	/* TODO: make the culling system better
	   visible_region.x += visible_region.x
	   visible_region.y += visible_region.y
	   visible_region.w += visible_region.w
	   visible_region.h += visible_region.h
	*/
	if t.texture_cache == nil || t.dirty {
		t.remakeTexture(visible_region)
		//		t.dirty = false
	}
}

func (t TileManager) Index(x, y int) int {
	return (x + t.x_offset) + ((y + t.y_offset) * t.width)
}

func (t *TileManager) Set(tile *Tile, x, y int) {
	t.storage[t.Index(x, y)] = tile
}

func (t *TileManager) Get(x, y int) *Tile {
	return t.storage[t.Index(x, y)]
}

func (t *TileManager) Fill(tile Tile, r Rect) {
	x1, y1, x2, y2 := r.AsInts()

	for y := y1; y < y2; y++ {
		for x := x1; x < x2; x++ {
			t.Set(&tile, x, y)
		}
	}
}

func (t *TileManager) Update(time *TimeManager) {
	for _, tile := range t.storage {
		tile.Update(time)
	}
}

func (t TileManager) To2DIndex(i int) (int, int) {
	return (i % t.width) - t.x_offset, (i / t.width) - t.y_offset

}

func (t *TileManager) remakeTexture(visible_region Rect) {
	//cache := ebiten.NewImage(int(w.window_width), int(w.window_height))
	t.texture_cache = ebiten.NewImage(t.width*t.tile_size, t.height*t.tile_size)

	discarded := 0

	for i, tile := range t.storage {
		tile_x, tile_y := t.To2DIndex(i)

		if tile == nil {
			discarded++
			continue
		}

		x1, y1, x2, y2 := visible_region.AsInts()

		if tile_x*(tile.sprites.sprite_width)+tile.sprites.sprite_width < x1 || tile_x*(tile.sprites.sprite_width) > x2 || tile_y*(tile.sprites.sprite_height)+tile.sprites.sprite_height < y1 || tile_y*(tile.sprites.sprite_height) > y2 {
			discarded++
			continue
		}

		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64((tile_x+t.x_offset)*tile.sprites.sprite_width), float64((tile_y+t.y_offset)*tile.sprites.sprite_height))
		t.texture_cache.DrawImage(tile.sprites.SpriteXY(tile.variant_x, tile.variant_y), op)
	}

	// fmt.Println("Discarded %d tiles out of %d", discarded, t.size)
}

func (t *TileManager) Draw(w *WindowManager) {
	w.DrawImage(t.texture_cache, -float64(t.x_offset*t.tile_size), -float64(t.y_offset*t.tile_size))
}
