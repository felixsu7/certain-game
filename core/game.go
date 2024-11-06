package core

import (
	"fmt"
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	TILE_SIZE = 16

	MAX_MAP_SIZE_X = 20
	MAX_MAP_SIZE_Y = 15

	LAYOUT_WIDTH  = 360
	LAYOUT_HEIGHT = 240

	WORLD_WIDTH  = 20
	WORLD_HEIGHT = 20

	TEST_CHARACTER_SPRITESHEET = "assets/16x16-RPG-characters/sprites/old-style/02-bard.png"
	TEST_TILESET               = "assets/tiles0.png"
)

var (
	TEST_RECT = NewRect(-20, -15, 25, 40)

	player_i    = 0
	camera_lock = true
)

const (
	LEFT  = 0
	RIGHT = 1
	DOWN  = 2
	UP    = 3
)

type Game struct {
	assets AssetManager
	world  WorldManager
	input  InputManager
	time   TimeManager
	audio  AudioManager
	save   SaveManager
	window WindowManager
	debug  DebugManager
}

func (g *Game) init() error {
	/*	g.world = World{
			player: Entity{
				sprites: &Spritesheet{
					sprite_width:  TILE_SIZE,
					sprite_height: TILE_SIZE,
					image:         g.assets.PNG(TEST_CHARACTER_SPRITESHEET),
				},
			},
		}
	*/
	g.world.Init(&g.assets)
	g.world.tiles.Refresh(&g.window)
	return nil
}

func (g *Game) Update() error {
	g.time.Update()
	g.input.Update()
	g.world.Update(&g.time)

	if g.input.JustControlled(BUTTON_X) {
		player_i--
	}
	if g.input.JustControlled(BUTTON_Y) {
		player_i++
	}
	if g.input.JustControlled(BUTTON_Z) {
		if camera_lock {
			camera_lock = false
		} else {
			camera_lock = true
		}
	}

	player := g.world.entities.Get(IntClamp(player_i, 0, 3))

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

	if g.input.Controlling(ANYTHING) && player.state.walking == 0 {
		player.state.walking = 1
	} else if g.input.Controlling(NOTHING) {
		player.state.walking = 0
	}

	if g.time.framesPassed%20 == 0 {
		player.UpdateAnimation()
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.window.RenderTo(screen)
	g.world.Draw(&g.window)
	ebitenutil.DebugPrint(screen, fmt.Sprintf("FPS: %.01f", ebiten.ActualFPS()))
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return LAYOUT_WIDTH, LAYOUT_HEIGHT
}

func NewGame(assets fs.FS) Game {
	g := Game{
		assets: NewAssetManager(assets),
		world:  NewWorldManager(TEST_RECT),
		input:  NewInputManager(),
		time:   NewTimeManager(),
		audio:  NewAudioManager(),
		save:   NewSaveManager(),
		window: NewWindowManager(1),
		debug:  NewDebugManager(),
	}
	err := g.init()
	if err != nil {
		panic(err)
	}

	return g
}
