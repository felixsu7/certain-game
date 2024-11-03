package core

import (
	"fmt"
	"image/color"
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

	TEST_CHARACTER_SPRITESHEET = "assets/16x16-RPG-characters/sprites/old-style/02-bard.png"
)

const (
	LEFT  = 0
	RIGHT = 1
	DOWN  = 2
	UP    = 3
)

type Game struct {
	assets  AssetManager
	world   World
	counter int
	input   InputManager
}

func (g *Game) init() error {
	g.world = World{
		player: Actor{
			sprites: &Spritesheet{
				sprite_width:  TILE_SIZE,
				sprite_height: TILE_SIZE,
				image:         g.assets.PNG(TEST_CHARACTER_SPRITESHEET),
			},
		},
	}
	return nil
}

func (g *Game) Update() error {
	g.counter++
	g.input.Update()

	if g.input.IsPressed(ebiten.KeyA) {
		g.world.player.Walk(LEFT)
	}
	if g.input.IsPressed(ebiten.KeyD) {
		g.world.player.Walk(RIGHT)
	}
	if g.input.IsPressed(ebiten.KeyS) {
		g.world.player.Walk(DOWN)
	}
	if g.input.IsPressed(ebiten.KeyW) {
		g.world.player.Walk(UP)
	}

	if g.input.IsPressingAnything() && g.world.player.state.walking == 0 {
		g.world.player.state.walking = 1
	} else if !g.input.IsPressingAnything() {
		g.world.player.state.walking = 0
	}

	g.world.player.Update()
	if g.counter%20 == 0 {
		g.world.player.UpdateAnimation()
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	sprite := g.world.player.Sprite()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(g.world.player.x, g.world.player.y)
	screen.DrawImage(sprite, op)
	ebitenutil.DebugPrint(screen, fmt.Sprintf("FPS: %.02f", ebiten.ActualFPS()))
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return LAYOUT_WIDTH, LAYOUT_HEIGHT
}

func NewGame(assets fs.FS) Game {
	/* return Game {
			world: World {
	            player: Actor{
				x: 0,
				y: 0,
	                sprites: Spritesheet {
	                    sprite_width: TILE_SIZE,
	                    sprite_height: TILE_SIZE,
	                    offset_x: 0,
	                    offset_y: 0,
	                    image: spritesheet,
	                },
			},
	            tiles: make([]Tile, MAX_MAP_SIZE_X*MAX_MAP_SIZE_Y),
	        },
			keyBuffer: make(map[ebiten.Key]bool),
	    }*/
	g := Game{
		assets: NewAssetManager(assets),
		input:  NewInputManager(),
	}
	err := g.init()
	if err != nil {
		panic(err)
	}

	return g
}
