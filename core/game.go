package core

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	TILE_SIZE = 16

	MAX_MAP_SIZE_X = 20
	MAX_MAP_SIZE_Y = 15

	LAYOUT_HEIGHT = 360

	WORLD_WIDTH  = 20
	WORLD_HEIGHT = 20

	TEST_CHARACTER_SPRITESHEET = "assets/16x16-RPG-characters/sprites/old-style/02-bard.png"
	TEST_TILESET               = "assets/tile_set.png"
)

var (
	TEST_RECT = NewMatrix2D(-125, 125, -125, 125)

	player_i    = 0
	camera_lock = true

	last_discarded = 0
)

const (
	LEFT  = 0
	RIGHT = 1
	DOWN  = 2
	UP    = 3
)

type Game struct {
	assets  AssetManager
	world   WorldManager
	input   InputManager
	time    TimeManager
	audio   AudioManager
	save    SaveManager
	window  WindowManager
	debug   DebugManager
	scene   SceneManager
	physics PhysicsManager
	sprites SpriteManager
}

func (g *Game) init() error {
	// TODO remove the need for assets manager
	g.world.Init(&g.assets, &g.window)
	return nil
}

func (g *Game) Update() error {
	g.time.Update()
	g.input.Update()
	g.world.Update(g)
	player := g.world.entities.Get(ClampInt(player_i, 0, 3))

	if g.input.JustControlled(BUTTON_X) {
		player_i--
		g.world.tiles.Refresh(&g.window)
	}
	if g.input.JustControlled(BUTTON_Y) {
		player_i++
		g.world.tiles.Refresh(&g.window)
	}
	if g.input.JustControlled(BUTTON_Z) {
		if camera_lock {
			camera_lock = false
		} else {
			camera_lock = true
		}
	}

	if g.input.JustControlled(BUTTON_A) {
		// DEBUG TODO
		fmt.Println("START DUMP")
		fmt.Println("Visible Region")
		fmt.Println(g.window.VisibleRegion())
		fmt.Println("Window Size")
		fmt.Println(g.window.window_width, g.window.window_height)
		fmt.Println("Camera Coords")
		fmt.Println(g.window.camera_x, g.window.camera_y)
		fmt.Println("Camera Zoom")
		fmt.Println(g.window.camera_zoom)
		fmt.Println("Last Discarded Tiles")
		fmt.Println(last_discarded)
		fmt.Println("Standing on")
		fmt.Println(g.world.tiles.Get(int(player.x), int(player.y)))
		fmt.Println(-float64(g.world.tiles.x_offset*g.world.tiles.tile_size), -float64(g.world.tiles.y_offset*g.world.tiles.tile_size))
		fmt.Println(g.world.tiles.texture_cache.Bounds().Dx(), g.world.tiles.texture_cache.Bounds().Dy())
	}

	if g.input.JustControlled(BUTTON_B) {
		if g.window.camera_zoom == 2.0 {
			g.window.Zoom(1.0)
		} else {
			g.window.Zoom(0.5)
		}
		g.world.tiles.Refresh(&g.window)
	}

	if g.input.JustControlled(BUTTON_C) {
		if g.window.camera_zoom == 0.5 {
			g.window.Zoom(1.0)
		} else {
			g.window.Zoom(2)
		}
		g.world.tiles.Refresh(&g.window)
	}

	if g.input.JustControlled(BUTTON_F) {
		if ebiten.IsFullscreen() {
			ebiten.SetFullscreen(false)
		} else {
			ebiten.SetFullscreen(true)
		}
		g.world.tiles.Refresh(&g.window)
	}

	if g.input.JustControlled(DEBUG) {
		return errors.New("Purposefully Exited.")
	}

	if g.input.Controlling(DIRECTION_LEFT) {
		player.Walk(LEFT)
	}
	if g.input.Controlling(DIRECTION_RIGHT) {
		player.Walk(RIGHT)
	}
	if g.input.Controlling(DIRECTION_DOWN) {
		player.Walk(DOWN)
	}
	if g.input.Controlling(DIRECTION_UP) {
		player.Walk(UP)
	}

	if player.x != g.window.camera_x || player.y != g.window.camera_y {
		if camera_lock {
			g.window.PositionCamera(player.x, player.y)
		}
		g.world.tiles.Refresh(&g.window)
	}

	if g.input.Controlling(NOTHING) {
		player.state.walking = 0
	}

	/*
		if g.time.framesPassed%20 == 0 {
			player.UpdateAnimation()
		}
	*/

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// TODO make RenderTo not needed in Game.Draw
	g.window.RenderTo(screen)
	g.world.Draw(&g.window)

	// TODO DEBUG
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("FPS: %.01f", ebiten.ActualFPS()), 0, 0)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("TPS: %.01f", ebiten.ActualTPS()), 0, 16)

}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	ratio := float64(outsideWidth) / float64(outsideHeight)
	return int(LAYOUT_HEIGHT * ratio), LAYOUT_HEIGHT
}

func NewGame(assets fs.FS) Game {
	g := Game{
		assets:  NewAssetManager(assets),
		input:   NewInputManager(),
		time:    NewTimeManager(),
		audio:   NewAudioManager(),
		save:    NewSaveManager(),
		debug:   NewDebugManager(),
		scene:   NewSceneManager(),
		physics: NewPhysicsManager(),
		sprites: NewSpriteManager(),
	}
	g.window = NewWindowManager(&g.sprites)
	g.world = NewWorldManager(TEST_RECT, g.window.sprites)
	err := g.init()
	if err != nil {
		panic(err)
	}

	return g
}
