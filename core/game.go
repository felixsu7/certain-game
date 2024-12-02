package core

import (
	"fmt"
	"io/fs"
	"math"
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
		g.sprite.RegisterTile(TileIDSetMain+TileID(i<<TileIDTileShift), SpritesheetTiles, i, 0)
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

	if g.input.JustControlled(ControlButtonB) {
		player.speed -= 1
	}
	if g.input.JustControlled(ControlButtonC) {
		player.speed += 1
	}

	g.state.playerID = EntityID(ClampInt(int(g.state.playerID), 1, 4))

	if g.input.JustControlled(ControlButtonZ) {
		if CameraLock {
			CameraLock = false
		} else {
			CameraLock = true
		}
	}

	if g.input.JustControlled(ControlDebug) {
		// TODO move this into DebugManager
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
		fmt.Println(g.state.world.tiles.Get(int(player.pos.x), int(player.pos.y)))
		fmt.Println("Player coordinates")
		fmt.Println(player.pos.x, player.pos.y)
	}

	if g.input.JustControlled(ControlButtonE) {
		g.draw.ZoomIn()
		g.Refresh()
	}

	if g.input.JustControlled(ControlButtonF) {
		g.draw.ZoomOut()
		g.Refresh()
	}

	if g.input.JustControlled(ControlButtonA) {
		for _, entity := range g.state.world.entities.storage {
			forceX := (g.random.Float() - 0.5) * 2
			forceY := (g.random.Float() - 0.5) * 2

			entity.Push(forceX*20, forceY*20)
		}
	}

	if g.input.Controlling(ControlButtonD) {
		for _, entity := range g.state.world.entities.storage {
			force := player.pos.Sub(entity.pos).Normalize()

			entity.Push(force.x*5, force.y*5)
		}
	}

	if g.input.JustControlled(ControlButtonY) {
		if ebiten.IsFullscreen() {
			ebiten.SetFullscreen(false)
		} else {
			ebiten.SetFullscreen(true)
		}
		g.Refresh()
	}

	if g.input.Controlling(ControlButtonX) {
		kind := EntityKindNPC + (EntityKind(DefaultPRNG.IntRanged(1, 4) << EntityKindMinorShift))
		npc := helperMakeNPCEntity(kind, Vector2D{player.pos.x + float64(DefaultPRNG.IntRanged(-5, 5)), player.pos.y + float64(DefaultPRNG.IntRanged(-5, 5))})
		g.state.world.entities.Add(&npc)
	}

	// TODO FIXME dont use InputManager's values
	if g.input.Controlling(ControlDirectionLeft) {
		player.Walk(GeneralDirectionLeft)
	}
	if g.input.Controlling(ControlDirectionRight) {
		player.Walk(GeneralDirectionRight)
	}
	if g.input.Controlling(ControlDirectionDown) {
		player.Walk(GeneralDirectionDown)
	}
	if g.input.Controlling(ControlDirectionUp) {
		player.Walk(GeneralDirectionUp)
	}

	if player.pos.x != g.draw.cameraX || player.pos.y != g.draw.cameraY {
		if CameraLock {
			g.draw.PositionCamera(player.pos.x, player.pos.y)
		}
		g.Refresh()
	}

	if g.input.Controlling(ControlNothing) {
		player.state.walking = 0
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// TODO make DrawTo not needed

	g.draw.DrawTo(screen)
	dc := DrawingContext{
		draw:    &g.draw,
		sprites: &g.sprite,
		random:  &g.random,
		time:    &g.time,
		state:   &g.state,
	}
	g.state.world.Draw(&dc)
	x, y := int(g.state.PlayerEntity().pos.x), int(g.state.PlayerEntity().pos.y)
	l, c := ConvertToLocal(x, y)

	// TODO use DebugManager
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("FPS: %.01f", ebiten.ActualFPS()), 0, 0)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("TPS: %.01f", ebiten.ActualTPS()), 0, 16)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Player Coordinates: %.01f, %.01f", g.state.PlayerEntity().pos.x, g.state.PlayerEntity().pos.y), 0, 32)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Chunk Coordinates: %d, %d", c.x, c.y), 0, 48)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Chunk Local Coordinates: %d, %d", l%16, l/16), 0, 64)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Standing on Tile: %X", g.state.world.tiles.Get(int(math.Round(g.state.PlayerEntity().pos.x)), int(math.Round(g.state.PlayerEntity().pos.y)))), 0, 80)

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

	err := g.init()
	if err != nil {
		panic(err)
	}

	return g
}

func (g *Game) Refresh() {
	g.state.world.Refresh()
}
