package core

import (
	"fmt"
	"io/fs"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	TileSize = 16

	LayoutHeight = 360

	TestEntitiesSpritesheetPath = "assets/16x16-RPG-characters/sprites/old-style/02-bard.png"
	TestTilesSpritesheetPath    = "assets/tile_set.png"
)

var (
	MapRect = NewMatrix2D(-125, 125, -125, 125)
	// MapRect = NewMatrix2D(-10, 10, -10, 10)

	PlayerID   EntityID = 0
	CameraLock          = true

	LastDiscardedTiles = 0
)

type Game struct {
	assets AssetManager
	input  InputManager
	time   TimeManager
	audio  AudioManager
	save   SaveManager
	draw   DrawManager
	debug  DebugManager
	scene  SceneManager
	sprite SpriteManager
	state  StateManager
	random RandomManager
}

func (g *Game) init() error {
	// TODO remove the need for assets manager
	g.state.world.Init(&g.assets, &g.draw)
	npcEntitySpritesheet := helperMakePlayerSpritesheet(g.assets.Image(TestEntitiesSpritesheetPath), 0)
	g.sprite.Set(1, &npcEntitySpritesheet)
	g.draw.PositionCamera(0, 0) // FIXME properly setup initial camera pos
	g.input.SetupDefaultKeymappings()
	return nil
}

func (g *Game) Update() error {
	dt := g.time.Update()
	g.input.Update()
	g.state.world.Update(dt, &g.state)

	if g.input.JustControlled(ButtonB) {
		PlayerID--
	}
	if g.input.JustControlled(ButtonC) {
		PlayerID++
	}

	PlayerID = EntityID(ClampInt(int(PlayerID), 0, 3))
	player, ok := (*g.state.world.entities.Get(PlayerID)).(*PlayerEntity)
	if !ok {
		fmt.Println("Invalid Player ID!")
		PlayerID = 0
	}
	if g.input.JustControlled(ButtonZ) {
		if CameraLock {
			CameraLock = false
		} else {
			CameraLock = true
		}
	}

	if g.input.JustControlled(Debug) {
		fmt.Println("START DUMP")
		fmt.Println("Visible Region")
		fmt.Println(g.draw.VisibleRegion())
		fmt.Println("Window Size")
		fmt.Println(g.draw.windowWidth, g.draw.windowHeight)
		fmt.Println("Camera Coords")
		fmt.Println(g.draw.cameraX, g.draw.cameraY)
		fmt.Println("Camera Zoom")
		fmt.Println(g.draw.cameraZoom)
		fmt.Println("Last Discarded Tiles")
		fmt.Println(LastDiscardedTiles)
		fmt.Println("Standing on")
		fmt.Println(g.state.world.tiles.Get(int(player.posX), int(player.posY)))
		fmt.Println("Player coordinates")
		fmt.Println(player.posX, player.posY)

		fmt.Println(-float64(g.state.world.tiles.xOffset*g.state.world.tiles.tileSize), -float64(g.state.world.tiles.yOffset*g.state.world.tiles.tileSize))
		fmt.Println(g.state.world.tiles.textureCache.Bounds().Dx(), g.state.world.tiles.textureCache.Bounds().Dy())
	}

	if g.input.JustControlled(ButtonE) {
		g.draw.ZoomIn()
		g.Refresh()
	}

	if g.input.JustControlled(ButtonF) {
		g.draw.ZoomOut()
		g.Refresh()
	}

	if g.input.JustControlled(ButtonA) {
		for _, entity := range g.state.world.entities.storage {
			if p, ok := (*entity).(*NPCEntity); ok {
				forceX := (g.random.Float() - 0.5) * 2
				forceY := (g.random.Float() - 0.5) * 2

				p.Push(forceX*20, forceY*20)
			}
		}
	}

	if g.input.Controlling(ButtonD) {
		for _, entity := range g.state.world.entities.storage {
			if p, ok := (*entity).(*NPCEntity); ok {
				deltaX := player.posX - p.posX
				deltaY := player.posY - p.posY

				deltaLength := VectorLength(deltaX, deltaY)

				if deltaLength == 0.0 {
					continue
				}

				forceX := deltaX / deltaLength
				forceY := deltaY / deltaLength

				p.Push(forceX, forceY)
			}
		}
	}

	if g.input.JustControlled(ButtonY) {
		if ebiten.IsFullscreen() {
			ebiten.SetFullscreen(false)
		} else {
			ebiten.SetFullscreen(true)
		}
		g.Refresh()
	}

	if g.input.Controlling(ButtonX) {
		spritesheet := helperMakePlayerSpritesheet(g.assets.Image(TestEntitiesSpritesheetPath), 0)
		npc := helperMakeNPCEntity(&spritesheet, player.posX+float64(DefaultPRNG.IntRanged(-5, 5)), player.posY+float64(DefaultPRNG.IntRanged(-5, 5)))
		g.state.world.entities.Add(&npc)
	}

	// TODO FIXME dont use InputManager's values
	if g.input.Controlling(LeftDirection) {
		player.Walk(DirectionLeft, &player.ComponentWalking)
	}
	if g.input.Controlling(RightDirection) {
		player.Walk(DirectionRight, &player.ComponentWalking)
	}
	if g.input.Controlling(DownDirection) {
		player.Walk(DirectionDown, &player.ComponentWalking)
	}
	if g.input.Controlling(UpDirection) {
		player.Walk(DirectionUp, &player.ComponentWalking)
	}

	if player.posX != g.draw.cameraX || player.posY != g.draw.cameraY {
		if CameraLock {
			g.draw.PositionCamera(player.posX, player.posY)
		}
		g.Refresh()
	}

	if g.input.Controlling(Nothing) {
		player.currentlyWalking = false
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// TODO make DrawTo not needed

	g.draw.DrawTo(screen)
	g.state.world.Draw(&g.draw)

	// TODO use DebugManager
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("FPS: %.01f", ebiten.ActualFPS()), 0, 0)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("TPS: %.01f", ebiten.ActualTPS()), 0, 16)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Entities Count: %d", g.state.world.entities.Count()), 0, 32)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	ratio := float64(outsideWidth) / float64(outsideHeight)
	return int(LayoutHeight * ratio), LayoutHeight
}

func NewGame(assetsFS fs.FS) Game {
	g := Game{
		assets: NewAssetManager(assetsFS),
		input:  NewInputManager(),
		time:   NewTimeManager(),
		audio:  NewAudioManager(),
		save:   NewSaveManager(),
		debug:  NewDebugManager(),
		scene:  NewSceneManager(),
		sprite: NewSpriteManager(),
		state:  NewStateManager(),
		random: NewRandomManager(rand.Uint64()),
	}

	// TODO FIXME good lord
	g.draw = NewDrawManager(&g.sprite)
	g.draw.coordScale = TileSize

	g.state.world = NewWorldManager(MapRect, TileSize)

	g.state.world.physics.time = &g.time

	err := g.init()
	if err != nil {
		panic(err)
	}

	return g
}

func (g *Game) Refresh() {
	g.state.world.Refresh()
}
