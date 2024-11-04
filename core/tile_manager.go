package core

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
)


type TileManager struct {
	storage []*Tile
	size    int
	width   int
	height  int
	dirty   bool
	texture_cache   *ebiten.Image
}

func NewTileManager(width, height int) TileManager {
	t := TileManager{
		storage: make([]*Tile, width*height),
		size:    width * height,
		width:   width,
		height:  height,
        dirty: true,
	}

	return t
}

func (t *TileManager) Refresh() bool {
	old := t.dirty
	t.dirty = true
	return old
}


func (t *TileManager) Set(tile *Tile, x, y int) {
	t.storage[x+y*t.width] = tile
}

func (t *TileManager) Get(x, y int) *Tile {
	return t.storage[x+y*t.width]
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

func (t *TileManager) Draw(w *WindowManager) {
    // WHAT THE FUCK IS THIS SPOOKY ASS ACTION IN THE DISTANCE????
	if t.dirty {
        t.dirty = false
		cache := ebiten.NewImage(int(w.window_width), int(w.window_height))
        fmt.Println("refresh")

		for i, tile := range t.storage {
			x, y := i%t.width, i/t.width
            
			if tile == nil {
				continue
			}
            /*
			if !w.VisibleRegion().Inside(float64(x), float64(y)) {
				continue
			}
            */

			op := &ebiten.DrawImageOptions{}
            op.GeoM.Translate(float64(x)*float64(tile.sprites.sprite_width), float64(y)*float64(tile.sprites.sprite_height))
			cache.DrawImage(tile.sprites.SpriteXY(tile.variant_x, tile.variant_y), op)
		}

		t.texture_cache = cache
	}

	w.DrawImage(t.texture_cache, 0.0, 0.0)
}
