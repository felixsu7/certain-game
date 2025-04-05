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
	cameraLock bool
	playerID   core.EntityID
}

func (ms *MainScene) Init(g *core.Game) error {
	g.Sprite.LoadSimpleSpritesheet(&g.Assets, TestTilesSpritesheetName, core.SpritesheetTiles, core.TileSize)
	g.Sprite.LoadSimpleSpritesheet(&g.Assets, TestHumanSpritesheetName, core.SpritesheetHuman, core.TileSize)

	// TODO FIXME lazy stuff
	for i := 0; i < 7; i++ {
		g.Sprite.RegisterTile(core.TileIDSetMain+core.TileID(i<<core.TileIDTileShift), core.SpritesheetTiles, i, 0)
	}

	g.World.Tiles.TileData[core.TileIDSetMain+5] = core.TileData{
		Solid: true,
	}
	g.World.Tiles.TileData[core.TileIDSetMain+4] = core.TileData{
		Friction: 0.0,
	}

	for y := 5; y > -5; y-- {
		for x := -5; x < 5; x++ {
			chunk := core.NewChunk(x, y)
			for i := range chunk.Tiles {
				chunk.SetLocalTile(i%16, i/16, core.RandomTile((i%16)+(x*16), (i/16)-(y*16), &g.Random))
			}

			g.World.Tiles.ChunkSet(x, y, &chunk)
		}
	}

	player1 := HelperMakePlayer(EntityKindPlayerRed, 1)
	g.World.Entities.Add(&player1)

	player2 := HelperMakePlayer(EntityKindPlayerPink, 2)
	g.World.Entities.Add(&player2)

	player3 := HelperMakePlayer(EntityKindPlayerBlue, 3)
	g.World.Entities.Add(&player3)

	player4 := HelperMakePlayer(EntityKindPlayerCyan, 4)
	g.World.Entities.Add(&player4)

	g.World.Entities.SetEntityKindFuncs(EntityKindPlayer, DefaultPlayerBehaviorFunc, DefaultPlayerSpriteFunc, HumanBoundingBoxFunc)
	g.World.Entities.SetEntityKindFuncs(EntityKindNPC, BasicNPCBehavior, DefaultNPCSpriteFunc, HumanBoundingBoxFunc)

	g.Graphics.PositionCamera(0, 0)
	g.Input.SetupDefaultKeymappings()

	ms.cameraLock = true
	ms.playerID = core.EntityID(1)

	g.Debug.AddDefaultGizmos()
	g.Debug.ToggleGizmo("basicExposedVariablesHUD", true)

	return nil
}

func (ms *MainScene) Load(g *core.Game) error {
	return nil
}

func (ms *MainScene) Unload(g *core.Game) error {
	return nil
}

func (ms *MainScene) Update(g *core.Game, dt float64) error {
	player := g.World.Entities.Storage[core.EntityID(ms.playerID)]

	if g.Input.JustControlled(core.ControlButtonB) {
		player.Speed -= 1
	}
	if g.Input.JustControlled(core.ControlButtonC) {
		player.Speed += 1
	}

	ms.playerID = core.EntityID(core.ClampInt(int(ms.playerID), 1, 4))

	if g.Input.JustControlled(core.ControlButtonZ) {
		if ms.cameraLock {
			ms.cameraLock = false
		} else {
			ms.cameraLock = true
		}

		g.Debug.ToggleExposure("FPS", ms.cameraLock)
	}

	if g.Input.JustControlled(core.ControlDebug) {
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
	}

	if g.Input.JustControlled(core.ControlButtonE) {
		g.Graphics.ZoomIn()
	}

	if g.Input.JustControlled(core.ControlButtonF) {
		g.Graphics.ZoomOut()
	}

	if g.Input.JustControlled(core.ControlButtonA) {
		for _, entity := range g.World.Entities.Storage {
			forceX := (g.Random.Float() - 0.5) * 2
			forceY := (g.Random.Float() - 0.5) * 2

			entity.Push(forceX*20, forceY*20)
		}
	}

	if g.Input.Controlling(core.ControlButtonD) {
		for _, entity := range g.World.Entities.Storage {
			force := player.Pos.Sub(entity.Pos).Normalize()

			entity.Push(force.X*5, force.Y*5)
		}
	}

	if g.Input.JustControlled(core.ControlButtonY) {
		if ebiten.IsFullscreen() {
			ebiten.SetFullscreen(false)
		} else {
			ebiten.SetFullscreen(true)
		}
	}

	if g.Input.Controlling(core.ControlButtonX) {
		kind := EntityKindNPC + (core.EntityKind(core.DefaultPRNG.IntRanged(1, 4) << core.EntityKindMinorShift))
		npc := HelperMakeNPCEntity(kind, core.Vector2D{X: player.Pos.X + float64(core.DefaultPRNG.IntRanged(-5, 5)), Y: player.Pos.Y + float64(core.DefaultPRNG.IntRanged(-5, 5))})
		g.World.Entities.Add(&npc)
	}

	if g.Input.Controlling(core.ControlDirectionLeft) {
		player.Walk(core.GeneralDirectionLeft)
	}
	if g.Input.Controlling(core.ControlDirectionRight) {
		player.Walk(core.GeneralDirectionRight)
	}
	if g.Input.Controlling(core.ControlDirectionDown) {
		player.Walk(core.GeneralDirectionDown)
	}
	if g.Input.Controlling(core.ControlDirectionUp) {
		player.Walk(core.GeneralDirectionUp)
	}

	if player.Pos.X != g.Graphics.CameraX || player.Pos.Y != g.Graphics.CameraY {
		if ms.cameraLock {
			g.Graphics.PositionCamera(player.Pos.X, player.Pos.Y)
		}
	}

	if g.Input.Controlling(core.ControlNothing) {
		player.State.Walking = 0
	}

	return nil
}

func (ms *MainScene) Draw(g *core.Game, screen *ebiten.Image) {
	g.World.Draw(g)

	player := g.World.Entities.Storage[ms.playerID]
	x, y := int(player.Pos.X), int(player.Pos.Y)
	l, c := core.ConvertToLocal(x, y)

	g.Debug.Expose("FPS", fmt.Sprintf("%.01f", ebiten.ActualFPS()))
	g.Debug.Expose("TPS", fmt.Sprintf("%.01f", ebiten.ActualTPS()))
	g.Debug.Expose("Player Coordinates", fmt.Sprintf("%.01f, %.01f", player.Pos.X, player.Pos.Y))
	g.Debug.Expose("Chunk Coordinates", fmt.Sprintf("%d, %d", c.X, c.Y))
	g.Debug.Expose("Chunk Local Coordinates", fmt.Sprintf("%d, %d", l%16, l/16))
	g.Debug.Expose("Standing on Tile", g.World.Tiles.Get(int(math.Round(player.Pos.X)), int(math.Round(player.Pos.Y))))
}
