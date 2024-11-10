package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	MAX_NEGATIVE_INTEGER = -(2 ^ 31 - 1)
	MAX_POSITIVE_INTEGER = (2 ^ 31 - 1)

	CULLING_TOLERANCE = TILE_SIZE
)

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
	spritesheets  map[int]*Spritesheet
}

func NewTileManager(rect Matrix2D, tile_size int) TileManager {
	x_offset := AbsInt(ClampInt(int(rect.x0), MAX_NEGATIVE_INTEGER, 0))
	y_offset := AbsInt(ClampInt(int(rect.y0), MAX_NEGATIVE_INTEGER, 0))
	width, height := int(rect.x1)+x_offset, int(rect.y1)+y_offset
	t := TileManager{
		storage:      make([]*Tile, width*height),
		size:         width * height,
		width:        width,
		height:       height,
		x_offset:     x_offset,
		y_offset:     y_offset,
		tile_size:    tile_size,
		dirty:        true,
		spritesheets: make(map[int]*Spritesheet),
	}
	return t
}

func (t TileManager) RegisterTile(kind int, spritesheet *Spritesheet) {
	t.spritesheets[kind] = spritesheet
}

func (t *TileManager) Refresh(w *WindowManager) {
	/* TODO: make the culling system better
	   visible_region.x += visible_region.x
	   visible_region.y += visible_region.y
	   visible_region.w += visible_region.w
	   visible_region.h += visible_region.h
	*/
	if t.texture_cache == nil || t.dirty {
		t.remakeTexture(w)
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

func (t *TileManager) Fill(tile Tile, rect Matrix2D) {
	x0, x1, y0, y1 := rect.AsInts()

	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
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

func (t *TileManager) remakeTexture(w *WindowManager) {
	t.texture_cache = ebiten.NewImage(int(w.raw_window_width), int(w.raw_window_height))
	x0, x1, y0, y1 := w.VisibleRegion().AsFloats()

	// t.texture_cache = ebiten.NewImage(LAYOUT_WIDTH, LAYOUT_HEIGHT) // TODO

	discarded := 0

	for i, tile := range t.storage {
		if tile == nil {
			discarded++
			continue
		}

		tile_size := float64(t.tile_size)

		int_tile_x, int_tile_y := t.To2DIndex(i)
		tile_x, tile_y := float64(int_tile_x)*w.camera_zoom, float64(int_tile_y)*w.camera_zoom

		// TODO remove the need of CULLING_TOLERANCE
		if (tile_x*(tile_size)+tile_size)/w.camera_zoom < x0-CULLING_TOLERANCE || (tile_x*(tile_size))/w.camera_zoom > x1 || (tile_y*(tile_size)+tile_size)/w.camera_zoom < y0-CULLING_TOLERANCE || (tile_y*(tile_size))/w.camera_zoom > y1 {
			discarded++
			continue
		}

		tile_sprite := tile.Sprite(t)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64((int_tile_x+t.x_offset)*t.tile_size), float64((int_tile_y+t.y_offset)*t.tile_size))
		t.texture_cache.DrawImage(tile_sprite, op)
	}

	//fmt.Println("Discarded %d tiles out of %d", discarded, t.size)
	last_discarded = discarded
}

func (t *TileManager) Draw(w *WindowManager) {
	if t.texture_cache == nil {
		t.remakeTexture(w)
	}
	w.DrawImage(t.texture_cache, -float64(t.x_offset*t.tile_size), -float64(t.y_offset*t.tile_size), TILE_LAYER)
}
