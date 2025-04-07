//go:build android

package acertainroguelikegame

import (
	"embed"

	"github.com/felixsu7/a-certain-roguelike-game/core"
	"github.com/hajimehoshi/ebiten/v2/mobile"
)

//go:embed game/assets
var ASSETS_FS embed.FS

func init() {
	g := core.NewGame(ASSETS_FS)
	mobile.SetGame(&g)
}

func Dummy() {}
