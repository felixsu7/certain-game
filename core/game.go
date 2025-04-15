package core

import (
	"io/fs"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	TileSize     = 16
	LayoutHeight = 400
	DefaultTPS   = 20
)

type Game struct {
	Screen *ebiten.Image
	Delta  float64

	Scenes       map[string]Scene
	CurrentScene Scene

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
		Random:   NewRandomManager(uint64(time.Now().UnixMilli())), //nolint:gosec
		Sprite:   NewSpriteManager(),
		Scenes:   make(map[string]Scene),
	}

	return g
}

func (g *Game) Init() error {
	ebiten.SetTPS(DefaultTPS)
	Logger.FlushLogs()
	Logger = &g.Debug
	g.SwitchScene("main")

	return nil
}

func (g *Game) Update() error {
	g.Delta = g.Time.Update()
	g.Delta = 1.0 / float64(ebiten.TPS())
	g.Input.Update(g)

	g.CurrentScene.Update(g, g.Delta)
	g.Debug.Update(g, g.Delta)

	if g.Time.framesPassed%ebiten.TPS() == 0 {
		g.Debug.FlushLogs()
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.Input.Capture()
	g.Screen = screen
	g.Graphics.WindowWidth = float64(screen.Bounds().Dx())
	g.Graphics.WindowHeight = float64(screen.Bounds().Dy())

	g.CurrentScene.Draw(g, screen)
	g.Debug.Draw(g, screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	ratio := float64(outsideWidth) / float64(outsideHeight)

	return int(LayoutHeight * ratio), LayoutHeight
}
