package core

import (
	"fmt"
	"image/color"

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
	dirty         bool
	texture_cache *ebiten.Image
	tile_width    int
	tile_height   int
}

func NewTileManager(r Rect, tile_width, tile_height int) TileManager {
	x_offset := IntAbs(IntClamp(int(r.x), MAX_NEGATIVE_INTEGER, 0))
	y_offset := IntAbs(IntClamp(int(r.y), MAX_NEGATIVE_INTEGER, 0))
	width, height := int(r.w)+x_offset, int(r.h)+y_offset
	t := TileManager{
		storage:     make([]*Tile, width*height),
		size:        width * height,
		width:       width,
		height:      height,
		x_offset:    x_offset,
		y_offset:    y_offset,
        // TODO: combine each other
		tile_width:  tile_width,
		tile_height: tile_height,
        // TODO: this doesnt work atm
		dirty:       true,
	}
	return t
}

func (t *TileManager) Refresh() bool {
	old := t.dirty
	t.dirty = true
	return old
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

func (t *TileManager) RefreshCache(w *WindowManager) {
	//cache := ebiten.NewImage(int(w.window_width), int(w.window_height))
	t.texture_cache = ebiten.NewImage(t.width*t.tile_width, t.height*t.tile_height)

	discarded := 0

	for i, tile := range t.storage {
		x, y := (i%t.width)-t.x_offset, (i/t.width)-t.y_offset

		if tile == nil {
			discarded++
			continue
		}

        // TODO: refactor this, split it up and extract functionality into functions, also readable
		if (x*(tile.sprites.sprite_width)+tile.sprites.sprite_width < int(w.VisibleRegion().x) || x*(tile.sprites.sprite_width) > int(w.VisibleRegion().w)) || (y*(tile.sprites.sprite_height)+tile.sprites.sprite_height < int(w.VisibleRegion().y) || y*(tile.sprites.sprite_height) > int(w.VisibleRegion().h)) {
			discarded++
			continue
		}

		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64((x+t.x_offset)*tile.sprites.sprite_width), float64((y+t.y_offset)*tile.sprites.sprite_height))
		t.texture_cache.DrawImage(tile.sprites.SpriteXY(tile.variant_x, tile.variant_y), op)
	}

	t.texture_cache.Set(0, 0, color.White)
	t.texture_cache.Set(int(w.window_width)-1, 0, color.White)
	t.texture_cache.Set(0, int(w.window_height)-1, color.White)
	t.texture_cache.Set(int(w.window_width)-1, int(w.window_height)-1, color.White)

	fmt.Println("Discarded %d tiles out of %d", discarded, t.size)
}

func (t *TileManager) Draw(w *WindowManager) {
	w.DrawImage(t.texture_cache, -float64(t.tile_width*t.x_offset), -float64(t.tile_height*t.y_offset))
}
