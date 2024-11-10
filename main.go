//go:build !android

package main

import (
	"embed"
	"log"

	"github.com/felixsu7/a-certain-roguelike-game/core"
	"github.com/hajimehoshi/ebiten/v2"
)

// For now, this is fine, but consider alternative ways
//
//go:embed assets
var ASSETS_FS embed.FS

func main() {
	g := core.NewGame(ASSETS_FS)

	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Hello, World!")
	if err := ebiten.RunGame(&g); err != nil {
		log.Fatal(err)
	}
}
