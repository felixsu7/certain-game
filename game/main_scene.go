package game

import (
	"fmt"
	"math"

	"github.com/felixsu7/a-certain-roguelike-game/core"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	TestHumanSpritesheetName = "human0"
	TestTilesSpritesheetName = "tile_set0"
)

type MainScene struct {
	cameraLock        bool
	playerID          core.EntityID
	tilePaintSelector core.TileID
}

func (ms *MainScene) Init(g *core.Game) error {
	ms.InitResources(g)
	ms.InitTiles(g)
	ms.InitEntities(g)
	ms.InitGizmos(g)

	g.Input.SetupDefaultKeymappings()
	ms.bindJustPressedKeys(g)
	ms.bindPressingKeys(g)

	ms.cameraLock = true

	ms.playerID = core.EntityDefaultPlayer
	ms.tilePaintSelector = core.TileIDSetMain

	g.Debug.GloballyEnabled = true

	return nil
}

func (ms *MainScene) InitResources(g *core.Game) {
	g.Sprite.LoadSimpleSpritesheet(
		&g.Assets,
		TestTilesSpritesheetName,
		core.SpritesheetTiles,
		core.TileSize,
	)
	g.Sprite.LoadSimpleSpritesheet(
		&g.Assets,
		TestHumanSpritesheetName,
		core.SpritesheetHuman,
		core.TileSize,
	)
}

func (ms *MainScene) InitTiles(g *core.Game) {
	// TODO FIXME lazy stuff
	for i := range 7 {
		g.Sprite.RegisterTile(
			core.TileIDSetMain+core.TileID(i<<core.TileIDTileShift), //nolint:gosec
			core.SpritesheetTiles,
			i,
			0,
		)
	}

	g.World.Tiles.TileData[core.TileIDSetMain+5] = core.TileData{
		Solid: true,
	}
	g.World.Tiles.TileData[core.TileIDSetMain+4] = core.TileData{
		Friction: 0.0,
	}

	for y := 20; y > -20; y-- {
		for x := -20; x < 20; x++ {
			chunk := core.NewChunk()
			for i := range chunk.Tiles {
				chunk.SetLocalTile(
					i%16,
					i/16,
					core.RandomTile((i%16)+(x*16), (i/16)-(y*16), &g.Random),
				)
			}

			g.World.Tiles.SetChunk(x, y, &chunk)
		}
	}
}

func (ms *MainScene) InitEntities(g *core.Game) {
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

func (ms *MainScene) InitGizmos(g *core.Game) {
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

		if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			return
		}

		cursorX, cursorY := ebiten.CursorPosition()
		g.Debug.Expose("Cursor Position", cursorX, cursorY)

		fx, fy := g.Graphics.ScreenToWorld(cursorX, cursorY)
		x, y := int(math.Floor(fx)), int(math.Ceil(fy))

		g.Debug.Expose("Cursor Position as Tile", x, y)
		g.World.Tiles.Set(x, y, ms.tilePaintSelector)
	})
	g.Debug.EnabledGizmos.Add("pointerTest")
	// g.Debug.ToggleGizmo("pointPlayerPos", true)
}

func (ms *MainScene) Load(g *core.Game) error {
	return nil
}

func (ms *MainScene) Unload(g *core.Game) error {
	return nil
}

func (ms *MainScene) Update(g *core.Game, dt float64) {
	player := g.World.Entities.Storage[ms.playerID]

	if ms.cameraLock {
		g.Graphics.PositionCamera(player.Pos.X+0.5, player.Pos.Y-0.5)
	}

	ms.exposeVariables(g)
}

func (ms *MainScene) Draw(g *core.Game, screen *ebiten.Image) {
	g.World.Draw(g)
}

func (ms *MainScene) exposeVariables(g *core.Game) {
	player := g.World.Entities.Storage[ms.playerID]
	x, y := int(player.Pos.X), int(player.Pos.Y)
	l, c := core.LocalAndChunkPos(x, y)

	g.Debug.Expose("FPS", fmt.Sprintf("%.01f", ebiten.ActualFPS()))
	g.Debug.Expose("TPS", fmt.Sprintf("%.01f", ebiten.ActualTPS()))
	g.Debug.Expose("Player Coordinates", fmt.Sprintf("%.01f, %.01f", player.Pos.X, player.Pos.Y))
	g.Debug.Expose("Chunk Coordinates", fmt.Sprintf("%d, %d", c.X, c.Y))
	g.Debug.Expose("Chunk Local Coordinates", fmt.Sprintf("%d, %d", l%16, l/16))
	g.Debug.Expose(
		"Standing on Tile",
		g.World.Tiles.Get(int(math.Round(player.Pos.X)), int(math.Round(player.Pos.Y))),
	)
	g.Debug.Expose("Player Velocity", player.Vel)
	g.Debug.Expose("Entity Count", len(g.World.Entities.Storage))
	g.Debug.Expose("Selected Tile", ms.tilePaintSelector)
}

func (ms *MainScene) bindPressingKeys(g *core.Game) {
	g.Input.BindPressingKey(core.ControlButtonD, func(*core.Game) {
		player := g.World.Entities.Storage[ms.playerID]

		for _, entity := range g.World.Entities.Storage {
			force := player.Pos.Sub(entity.Pos).Normalize()

			entity.Push(force.X*5, force.Y*5)
		}
	})

	g.Input.BindPressingKey(core.ControlButtonX, func(*core.Game) {
		player := g.World.Entities.Storage[ms.playerID]

		kind := EntityKindNPC + (core.EntityKind(core.DefaultPRNG.IntRanged(1, 4) << core.EntityKindMinorShift)) //nolint:gosec
		npc := HelperMakeNPCEntity(
			kind,
			core.Vector2D{
				X: player.Pos.X + float64(core.DefaultPRNG.IntRanged(-5, 5)),
				Y: player.Pos.Y + float64(core.DefaultPRNG.IntRanged(-5, 5)),
			},
		)
		g.World.Entities.Add(&npc)
	})

	g.Input.BindPressingKey(core.ControlDirectionLeft, func(*core.Game) {
		player := g.World.Entities.Storage[ms.playerID]

		player.Walk(core.GeneralDirectionLeft)
	})
	g.Input.BindPressingKey(core.ControlDirectionRight, func(*core.Game) {
		player := g.World.Entities.Storage[ms.playerID]

		player.Walk(core.GeneralDirectionRight)
	})
	g.Input.BindPressingKey(core.ControlDirectionDown, func(*core.Game) {
		player := g.World.Entities.Storage[ms.playerID]

		player.Walk(core.GeneralDirectionDown)
	})
	g.Input.BindPressingKey(core.ControlDirectionUp, func(*core.Game) {
		player := g.World.Entities.Storage[ms.playerID]

		player.Walk(core.GeneralDirectionUp)
	})
	g.Input.BindPressingKey(core.ControlNothing, func(*core.Game) {
		player := g.World.Entities.Storage[ms.playerID]

		player.State.Walking = 0
	})
}

func (ms *MainScene) bindJustPressedKeys(g *core.Game) {
	/*
		g.Input.BindJustPressedKey(core.ControlButtonB, func(*core.Game) {
			player := g.World.Entities.Storage[core.EntityID(ms.playerID)]

			player.Speed -= 1
		})
		g.Input.BindJustPressedKey(core.ControlButtonC, func(*core.Game) {
			player := g.World.Entities.Storage[core.EntityID(ms.playerID)]

			player.Speed += 1
		})
	*/
	g.Input.BindJustPressedKey(core.ControlButtonB, func(*core.Game) {
		ms.tilePaintSelector--
		ms.tilePaintSelector = core.TileID( //nolint:gosec
			core.ClampInt(
				int(ms.tilePaintSelector),
				int(core.TileIDSetMain),
				int(core.TileIDSetMain)+6,
			),
		)
	})
	g.Input.BindJustPressedKey(core.ControlButtonC, func(*core.Game) {
		ms.tilePaintSelector++
		ms.tilePaintSelector = core.TileID( //nolint:gosec
			core.ClampInt(
				int(ms.tilePaintSelector),
				int(core.TileIDSetMain),
				int(core.TileIDSetMain)+6,
			),
		)
	})

	g.Input.BindJustPressedKey(core.ControlButtonZ, func(*core.Game) {
		if ms.cameraLock {
			ms.cameraLock = false
		} else {
			ms.cameraLock = true
		}
	})

	g.Input.BindJustPressedKey(core.ControlDebug, func(*core.Game) {
		g.World.Tiles.Refresh(g)
		// core.PublicSolidTiles = make(map[core.IntPosition]core.AABB)
		/* TODO Convert to g.Debug.Expose
		player := g.World.Entities.Storage[ms.playerID]

		// TODO move this into DebugManager
		fmt.Println("START DUMP")
		fmt.Println("Visible Region")
		fmt.Println(g.Graphics.VisibleRegion())
		fmt.Println("Window Size")
		fmt.Println(g.Graphics.WindowWidth, g.Graphics.WindowHeight)
		fmt.Println("Camera Coords")
		fmt.Println(g.Graphics.CameraX, g.Graphics.CameraY)
		fmt.Println("Camera Zoom")
		fmt.Println(g.Graphics.CameraZoom)
		fmt.Println("Standing on")
		fmt.Println(g.World.Tiles.Get(int(player.Pos.X), int(player.Pos.Y)))
		fmt.Println("Player coordinates")
		fmt.Println(player.Pos.X, player.Pos.Y)
		*/
	})

	g.Input.BindJustPressedKey(core.ControlButtonE, func(*core.Game) {
		g.Graphics.ZoomIn()
	})

	g.Input.BindJustPressedKey(core.ControlButtonF, func(*core.Game) {
		g.Graphics.ZoomOut()
	})

	g.Input.BindJustPressedKey(core.ControlButtonA, func(*core.Game) {
		for _, entity := range g.World.Entities.Storage {
			forceX := (g.Random.Float() - 0.5) * 2
			forceY := (g.Random.Float() - 0.5) * 2

			entity.Push(forceX*20, forceY*20)
		}
	})

	g.Input.BindJustPressedKey(core.ControlButtonY, func(*core.Game) {
		if ebiten.IsFullscreen() {
			ebiten.SetFullscreen(false)
		} else {
			ebiten.SetFullscreen(true)
		}
	})
}
