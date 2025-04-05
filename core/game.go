package core

import (
	"io/fs"
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

const TileSize = 16
const LayoutHeight = 360

type Game struct {
	screen *ebiten.Image
	Delta  float64

	scenes       map[string]Scene
	currentScene Scene

	Assets   AssetManager
	Input    InputManager
	Time     TimeManager
	Audio    AudioManager
	Save     SaveManager
	Graphics GraphicsManager
	Debug    DebugManager
	Sprite   SpriteManager
	World    WorldManager
	Random   RandomManager
}

func NewGame(assetsFS fs.FS) Game {
	g := Game{
		Assets:   NewAssetManager(assetsFS),
		Input:    NewInputManager(),
		Time:     NewTimeManager(),
		Graphics: NewGraphicsManager(),
		Audio:    NewAudioManager(),
		Save:     NewSaveManager(),
		Debug:    NewDebugManager(),
		World:    NewWorldManager(),
		Random:   NewRandomManager(uint64(time.Now().UnixMilli())),
		Sprite:   NewSpriteManager(),
		scenes:   make(map[string]Scene, 1),
	}

	return g
}

func (g *Game) Init() error {
	ebiten.SetTPS(20)
	g.Switch("main")

	return nil
}

func (g *Game) Update() error {
	g.Delta = g.Time.Update()
	g.Input.Update()
	g.World.Update(g)
	g.currentScene.Update(g, g.Delta)

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.screen = screen
	g.Graphics.WindowWidth = float64(screen.Bounds().Dx())
	g.Graphics.WindowHeight = float64(screen.Bounds().Dy())

	g.currentScene.Draw(g, screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	ratio := float64(outsideWidth) / float64(outsideHeight)
	return int(LayoutHeight * ratio), LayoutHeight
}

type Scene interface {
	Update(*Game, float64) error
	Draw(*Game, *ebiten.Image)
	Init(*Game) error
	Load(*Game) error
	Unload(*Game) error
}

func (g *Game) Add(scene Scene, name string) {
	scene.Init(g)
	g.scenes[name] = scene
}

func (g *Game) Switch(name string) {
	newScene, exists := g.scenes[name]
	if !exists {
		log.Fatal("scene ", name, " not found")
		return
	}
	if g.currentScene != nil {
		g.currentScene.Unload(g)
	}
	g.currentScene = newScene
	g.currentScene.Load(g)
}
