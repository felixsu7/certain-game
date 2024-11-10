//go:build linux && !android

package main

import (
	"embed"
	"log"
	"os"
	"runtime/pprof"

	"github.com/felixsu7/a-certain-roguelike-game/core"
	"github.com/hajimehoshi/ebiten/v2"
)

// For now, this is fine, but consider alternative ways
//
//go:embed assets
var ASSETS_FS embed.FS

// MASSIVE TODO move all of this shit into somewhere else, maybe use DebugManager lol

func main() {
	profile, err := os.Create("cpu.prof")
	if err != nil {
		log.Fatal(err)
	}
	pprof.StartCPUProfile(profile)
	g := core.NewGame(ASSETS_FS)

	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Hello, World!")
	if err := ebiten.RunGame(&g); err != nil {
		pprof.StopCPUProfile()
		log.Fatal(err)
	}

}
