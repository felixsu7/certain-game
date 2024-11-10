package core

import "github.com/hajimehoshi/ebiten/v2"

type Tile interface {
	Sprite(*TileManager) *ebiten.Image
	Update(*Game)
}

type DefaultTile struct {
	kind int
}

func (t DefaultTile) Sprite(tm *TileManager) *ebiten.Image {
	// TODO better way for handling this
	return tm.spritesheets[t.kind].Sprite(t.kind)
}

func (t *DefaultTile) Update(g *Game) {
	return
}
