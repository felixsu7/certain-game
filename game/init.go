package game

import (
	"github.com/felixsu7/certain-game/core"
	"github.com/hajimehoshi/ebiten/v2"
)

func initResources(g *core.Game) {
	g.Sprite.LoadSimpleSpritesheet(
		&g.Assets,
		TestTilesSpritesheetName,
		SpritesheetTiles,
		core.TileSize,
	)
	g.Sprite.LoadSimpleSpritesheet(
		&g.Assets,
		TestHumanSpritesheetName,
		SpritesheetHuman,
		core.TileSize,
	)
}

func initTiles(g *core.Game) {
	// TODO FIXME lazy stuff
	for i := range registeredTiles {
		g.Sprite.RegisterTileSprite(
			core.TileIDSetMain+core.TileID(i<<core.TileIDTileShift), //nolint:gosec
			SpritesheetTiles,
			i,
			0,
		)
	}

	g.World.Tiles.TileData[core.TileIDSetMain+5] = core.TileData{
		Solid: true,
	}
	g.World.Tiles.TileData[core.TileIDSetMain+4] = core.TileData{
		Friction: 1.0,
	}
}

func initEntities(g *core.Game) {
	player1 := HelperMakePlayer(EntityKindPlayerRed, 1)
	g.World.Entities.Add(&player1)
	/*
		player2 := HelperMakePlayer(EntityKindPlayerPink, 2)
		g.World.Entities.Add(&player2)

		player3 := HelperMakePlayer(EntityKindPlayerBlue, 3)
		g.World.Entities.Add(&player3)

		player4 := HelperMakePlayer(EntityKindPlayerCyan, 4)
		g.World.Entities.Add(&player4)
	*/
	g.World.Entities.SetEntityKindFuncs(
		EntityKindPlayer,
		DefaultPlayerBehaviorFunc,
		DefaultHumanSpriteFunc,
		HumanBoundingBoxFunc,
	)
	g.World.Entities.SetEntityKindFuncs(
		EntityKindNPC,
		BasicNPCBehavior,
		DefaultHumanSpriteFunc,
		HumanBoundingBoxFunc,
	)
}

func (ms *MainScene) initGizmos(g *core.Game) {
	g.Debug.AddDefaultGizmos()
	g.Debug.AddGizmo("pointPlayerPos", func(g *core.Game, i *ebiten.Image) {
		if i == nil {
			return
		}

		player := g.World.Entities.Storage[ms.playerID]

		img := ebiten.NewImage(128, 128)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(0.25, 0.25)
		img.DrawImage(g.Sprite.Tile(258), op)

		// vector.DrawFilledCircle(img, float32(x), float32(y), 5, color.White, true)

		g.Graphics.Draw(i, img, player.Pos.X*16, player.Pos.Y*16)
	})
	g.Debug.EnabledGizmos.Add("basicExposedVariablesHUD")

	g.Debug.AddGizmo("pointerTest", func(g *core.Game, i *ebiten.Image) {
		if i == nil {
			return
		}

		for _, cursor := range g.Input.Cursors {
			if !cursor.IsTouch && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
				continue
			}

			g.Debug.Expose("Cursor Position", cursor.Pos.X, cursor.Pos.Y)

			fx, fy := g.Graphics.ScreenToWorld(cursor.Pos.X, cursor.Pos.Y)
			x, y := core.PointToWorld(fx, fy)

			g.Debug.Expose("Cursor Position as Tile", x, y)
			g.World.Tiles.Set(x, y, ms.tilePaintSelector)
		}
	})
	g.Debug.EnabledGizmos.Add("pointerTest")
	// g.Debug.ToggleGizmo("pointPlayerPos", true)
}
