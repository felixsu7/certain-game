package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

// EntityDrawDescriber Describes how an entity should be drawn, might turned into a generic struct
type EntityDrawDescriber struct {
	Source *ebiten.Image
	PosX   float64
	PosY   float64
}
