//go:build wasm

package main

import (
	"embed"
	"log"

	"github.com/felixsu7/a-certain-roguelike-game/core"
	"github.com/felixsu7/a-certain-roguelike-game/game"
	"github.com/hajimehoshi/ebiten/v2"
)

// For now, this is fine, but consider alternative ways
//
//go:embed game/assets
var ASSETS_FS embed.FS

func main() {
	g := core.NewGame(ASSETS_FS)
	g.AddScene(&game.MainScene{}, "main")

	if err := g.Init(); err != nil {
		log.Fatal(err)
	}

	if err := ebiten.RunGame(&g); err != nil {
		log.Fatal(err)
	}
}
