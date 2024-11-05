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

	LAYOUT_WIDTH  = 320
	LAYOUT_HEIGHT = 240

	WORLD_WIDTH  = 20
	WORLD_HEIGHT = 20

	TEST_CHARACTER_SPRITESHEET = "assets/16x16-RPG-characters/sprites/old-style/02-bard.png"
	TEST_TILESET               = "assets/tiles0.png"
)

var (
	TEST_RECT = NewRect(-10, -15, 25, 40)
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
	player_spritesheet := &Spritesheet{
		sprite_width:  TILE_SIZE,
		sprite_height: TILE_SIZE,
		image:         g.assets.PNG(TEST_CHARACTER_SPRITESHEET),
	}
	tile_spritesheet := &Spritesheet{
		sprite_width:  TILE_SIZE,
		sprite_height: TILE_SIZE,
		image:         g.assets.PNG(TEST_TILESET),
	}
	player := NewEntity(0, 0, player_spritesheet)
	tile := Tile{
		kind:      0,
		sprites:   tile_spritesheet,
		variant_x: 1,
		variant_y: 0,
	}
	g.world.entities.Add(&player)
	g.world.tiles.Fill(tile, TEST_RECT)
	g.world.tiles.Set(&Tile{
		sprites:   tile_spritesheet,
		variant_x: 3,
		variant_y: 1,
	}, 0, 0)
	return nil
}

func (g *Game) Update() error {
	g.time.Update()
	g.input.Update()
	g.world.Update(&g.time)

	player := g.world.entities.Get(0)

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

	g.window.PositionCamera(player.x, player.y)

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
	g.world.tiles.RefreshCache(&g.window)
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
