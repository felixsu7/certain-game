//go:build android

package mobile

import (
	"embed"

	"github.com/felixsu7/certain-game/core"
	"github.com/felixsu7/certain-game/game"
	"github.com/hajimehoshi/ebiten/v2/mobile"
)

//go:embed game/assets
var ASSETS_FS embed.FS

func init() {
	g := core.NewGame(ASSETS_FS)
	g.AddScene(&game.MainScene{}, "main")

	if err := g.Init(); err != nil {
		panic(err)
	}

	mobile.SetGame(&g)
}

func Dummy() {}
