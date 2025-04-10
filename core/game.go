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
		scenes:   make(map[string]Scene),
	}

	return g
}

func (g *Game) Init() error {
	ebiten.SetTPS(DefaultTPS)
	Logger.FlushLogs()
	Logger = &g.Debug
	g.Debug.AddGizmo("solidTileAABBs", func(g *Game, i *ebiten.Image) {
		if i == nil {
			return
		}

		img := ebiten.NewImage(128, 128)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(0.25, 0.25)
		img.DrawImage(g.Sprite.Tile(261), op)

		// vector.DrawFilledCircle(img, float32(x), float32(y), 5, color.White, true)
		/*
			for _, aabb := range PublicSolidTiles {
				g.Graphics.Draw(i, img, aabb.Center.X*16, aabb.Center.Y*16)
			}
			g.Debug.Expose("publicSolidTileAABBs", PublicSolidTiles)
		*/
	})
	g.Debug.ToggleGizmo("solidTileAABBs", true)
	newGrad2ConstArray()
	g.SwitchScene("main")

	return nil
}

func (g *Game) Update() error {
	g.Delta = g.Time.Update()
	g.Delta = 1.0 / DefaultTPS
	g.Input.Update(g)
	g.World.Update(g)

	g.currentScene.Update(g, g.Delta)
	g.Debug.Update(g, g.Delta)
	if g.Time.framesPassed%DefaultTPS == 0 {
		g.Debug.FlushLogs()
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.Input.Capture()
	g.screen = screen
	g.Graphics.WindowWidth = float64(screen.Bounds().Dx())
	g.Graphics.WindowHeight = float64(screen.Bounds().Dy())

	g.currentScene.Draw(g, screen)
	g.Debug.Draw(g, screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	ratio := float64(outsideWidth) / float64(outsideHeight)
	return int(LayoutHeight * ratio), LayoutHeight
	// return outsideWidth, outsideHeight
}

type Scene interface {
	Update(*Game, float64)
	Draw(*Game, *ebiten.Image)
	Init(*Game) error
	Load(*Game) error
	Unload(*Game) error
}

func (g *Game) AddScene(scene Scene, name string) {
	if err := scene.Init(g); err != nil {
		g.Debug.Error("Scenes", "Error initing scene %s: %#v", name, err)
	}
	g.scenes[name] = scene
}

func (g *Game) SwitchScene(name string) {
	newScene, exists := g.scenes[name]
	if !exists {
		g.Debug.Error("Scenes", "scene %s not found!", name)
		return
	}
	if g.currentScene != nil {
		if err := g.currentScene.Unload(g); err != nil {
			g.Debug.Error("Scenes", "Error unloading current scene: %#v", err)
		}
	}
	g.currentScene = newScene
	if err := g.currentScene.Load(g); err != nil {
		g.Debug.Error("Scenes", "Error loading scene %s: %#v", name, err)
	}
}
