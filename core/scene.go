package core

import "github.com/hajimehoshi/ebiten/v2"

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

	g.Scenes[name] = scene
}

func (g *Game) SwitchScene(name string) {
	newScene, exists := g.Scenes[name]
	if !exists {
		g.Debug.Error("Scenes", "scene %s not found!", name)

		return
	}

	if g.CurrentScene != nil {
		if err := g.CurrentScene.Unload(g); err != nil {
			g.Debug.Error("Scenes", "Error unloading current scene: %#v", err)
		}
	}

	g.CurrentScene = newScene
	if err := g.CurrentScene.Load(g); err != nil {
		g.Debug.Error("Scenes", "Error loading scene %s: %#v", name, err)
	}
}
