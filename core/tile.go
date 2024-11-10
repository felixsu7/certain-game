package core

import "github.com/hajimehoshi/ebiten/v2"

type Tile struct {
	kind int
}

func (t Tile) Sprite(tm *TileManager) *ebiten.Image {
	// TODO better way for handling this
	return tm.spritesheets[t.kind].Sprite(t.kind)
}

func (t *Tile) Update(time *TimeManager) {
	return
}
