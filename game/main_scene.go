package game

import (
	"fmt"
	"math"

	"github.com/felixsu7/a-certain-roguelike-game/core"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	TestHumanSpritesheetName = "human0"
	TestTilesSpritesheetName = "tile_set0"
)

var (
	// MapRect = NewMatrix2D(-10, 10, -10, 10)

	CameraLock = true

	LastDiscardedTiles = 0
	playerID           = core.EntityID(1)
)

type MainScene struct {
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
				chunk.Set(i%16, i/16, g.World.Gen.RandomTile((i%16)+(x*16), (i/16)-(y*16), &g.Random))
			}

			g.World.Tiles.ChunkSet(x, y, &chunk)
		}
	}

	player1 := HelperMakePlayer(EntityKindPlayerRed, 1)
	g.World.Entities.Add(&player1)
	/*
		player2 := em.helperMakePlayer(EntityKindPlayerPink, 2)
		em.Add(&player2)

		player3 := em.helperMakePlayer(EntityKindPlayerBlue, 3)
		em.Add(&player3)

		player4 := em.helperMakePlayer(EntityKindPlayerCyan, 4)
		em.Add(&player4)
	*/
	g.World.Entities.SetEntityKindFuncs(EntityKindPlayer, DefaultPlayerBehaviorFunc, DefaultPlayerSpriteFunc, HumanBoundingBoxFunc)
	g.World.Entities.SetEntityKindFuncs(EntityKindNPC, BasicNPCBehavior, DefaultNPCSpriteFunc, HumanBoundingBoxFunc)

	g.Graphics.PositionCamera(0, 0)
	g.Input.SetupDefaultKeymappings()

	return nil
}

func (ms *MainScene) Load(g *core.Game) error {
	return nil
}

func (ms *MainScene) Unload(g *core.Game) error {
	return nil
}

func (ms *MainScene) Update(g *core.Game, dt float64) error {
	player := g.World.Entities.Get(core.EntityID(playerID))

	if g.Input.JustControlled(core.ControlButtonB) {
		player.Speed -= 1
	}
	if g.Input.JustControlled(core.ControlButtonC) {
		player.Speed += 1
	}

	playerID = core.EntityID(core.ClampInt(int(playerID), 1, 4))

	if g.Input.JustControlled(core.ControlButtonZ) {
		if CameraLock {
			CameraLock = false
		} else {
			CameraLock = true
		}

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
		fmt.Println("Last Discarded Tiles")
		fmt.Println(LastDiscardedTiles)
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
		if CameraLock {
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

	player := g.World.Entities.Get(playerID)
	x, y := int(player.Pos.X), int(player.Pos.Y)
	l, c := core.ConvertToLocal(x, y)

	// TODO use DebugManager
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("FPS: %.01f", ebiten.ActualFPS()), 0, 0)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("TPS: %.01f", ebiten.ActualTPS()), 0, 16)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Player Coordinates: %.01f, %.01f", player.Pos.X, player.Pos.Y), 0, 32)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Chunk Coordinates: %d, %d", c.X, c.Y), 0, 48)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Chunk Local Coordinates: %d, %d", l%16, l/16), 0, 64)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Standing on Tile: %X", g.World.Tiles.Get(int(math.Round(player.Pos.X)), int(math.Round(player.Pos.Y)))), 0, 80)

}
