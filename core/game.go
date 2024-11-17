package core

import (
	"fmt"
	"io/fs"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	TileSize = 16

	LayoutHeight = 360

	TestHumanSpritesheetName = "human0"
	TestTilesSpritesheetName = "tile_set0"
)

var (
	MapRect = NewMatrix2D(-125, 125, -125, 125)
	// MapRect = NewMatrix2D(-10, 10, -10, 10)

	CameraLock = true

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
	g.sprite.LoadSimpleSpritesheet(TestTilesSpritesheetName, SpritesheetTiles, TileSize)
	g.sprite.LoadSimpleSpritesheet(TestHumanSpritesheetName, SpritesheetHuman, TileSize)

	// TODO FIXME lazy stuff
	for i := 0; i < 7; i++ {
		g.sprite.RegisterTile(TileID(i+1), SpritesheetTiles, i, 0)
	}

	g.state.world.Init()
	g.state.SetPlayerEntity(EntityDefaultPlayer)
	g.draw.PositionCamera(0, 0) // FIXME properly setup initial camera pos
	g.input.SetupDefaultKeymappings()
	return nil
}

func (g *Game) Update() error {
	dt := g.time.Update()
	uc := InferUpdateContext(&g.state, dt)
	g.input.Update()
	g.state.world.Update(&uc)

	player := g.state.PlayerEntity()

	if g.input.JustControlled(ButtonB) {
		g.state.playerID--
	}
	if g.input.JustControlled(ButtonC) {
		g.state.playerID++
	}

	g.state.playerID = EntityID(ClampInt(int(g.state.playerID), 1, 4))

	if g.input.JustControlled(ButtonZ) {
		if CameraLock {
			CameraLock = false
		} else {
			CameraLock = true
		}
	}

	if g.input.JustControlled(Debug) {
		// TODO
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
			forceX := (g.random.Float() - 0.5) * 2
			forceY := (g.random.Float() - 0.5) * 2

			entity.Push(forceX*20, forceY*20)
		}
	}

	if g.input.Controlling(ButtonD) {
		for _, entity := range g.state.world.entities.storage {
			deltaX := player.posX - entity.posX
			deltaY := player.posY - entity.posY

			deltaLength := VectorLength(deltaX, deltaY)

			if deltaLength == 0.0 {
				continue
			}

			forceX := deltaX / deltaLength
			forceY := deltaY / deltaLength

			entity.Push(forceX*5, forceY*5)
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
		kind := EntityKindNPCRed + EntityKind(DefaultPRNG.IntRanged(0, 3)*1_0000)
		npc := helperMakeNPCEntity(kind, player.posX+float64(DefaultPRNG.IntRanged(-5, 5)), player.posY+float64(DefaultPRNG.IntRanged(-5, 5)))
		g.state.world.entities.Add(&npc)
	}

	// TODO FIXME dont use InputManager's values
	if g.input.Controlling(LeftDirection) {
		player.Walk(GeneralDirectionLeft)
	}
	if g.input.Controlling(RightDirection) {
		player.Walk(GeneralDirectionRight)
	}
	if g.input.Controlling(DownDirection) {
		player.Walk(GeneralDirectionDown)
	}
	if g.input.Controlling(UpDirection) {
		player.Walk(GeneralDirectionUp)
	}

	if player.posX != g.draw.cameraX || player.posY != g.draw.cameraY {
		if CameraLock {
			g.draw.PositionCamera(player.posX, player.posY)
		}
		g.Refresh()
	}

	if g.input.Controlling(Nothing) {
		player.state.walking = 0
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// TODO make DrawTo not needed

	g.draw.DrawTo(screen)
	dc := DrawContext{
		draw:    &g.draw,
		sprites: &g.sprite,
		random:  &g.random,
		time:    &g.time,
	}
	g.state.world.Draw(&dc)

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
		state:  NewStateManager(),
		random: NewRandomManager(uint64(time.Now().UnixMilli())),
	}

	// TODO FIXME good lord
	g.sprite = NewSpriteManager(&g.assets)
	g.state.random = &g.random

	g.draw = NewDrawManager()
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
