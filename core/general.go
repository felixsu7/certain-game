package core

type Drawable interface {
	Draw(*DrawManager, *SpriteManager) int
}

type Updatable interface {
	Update(*StateManager, float64) int
}
