package core

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
)

type EntityState struct {
	walking          float64
	generalDirection int
	startMoving      float64
	stopMoving       float64
}

type Entity struct {
	id                 int
	kind               int
	hasDefaultBehavior bool
	posX               float64
	posY               float64
	velocityX          float64
	velocityY          float64
	friction           float64
	speedLimit         float64
	// TODO maybe bring back acceleration and make them decay instead of zeroing them at the end
	speed       float64
	spritesheet *Spritesheet
	// TODO how do you make this flexible?
	state EntityState
}

/*
func NewEntity(x, y float64, spritesheet *Spritesheet) Entity {
	return Entity{
		x:       x,
		y:       y,
		sprites: spritesheet,
		state:   EntityState{},
	}
}
*/

func (e Entity) ShouldDraw(r *Matrix2D) bool {
	// TODO FIXME for now...
	return true
}

func (e *Entity) Move(x, y float64) {
	e.posX += x
	e.posY += y
}

func (e *Entity) Push(x, y float64) {
	e.velocityX += x
	e.velocityY += y
}

func DefaultNPCSpriteFunc(e *Entity, sm *SpriteManager) *ebiten.Image {
	// TODO FIXME do better
	walking := int(e.state.walking)
	spritesheet := sm.Get(1)
	if walking != 0 {
		if walking%30 > 15 {
			walking = -1
		} else {
			walking = 1
		}
	}

	switch e.state.generalDirection {
	// TODO: make flexible variant
	case LeftDirection:
		return spritesheet.SpriteXY(1+walking, 1)
	case RightDirection:
		return spritesheet.SpriteXY(1+walking, 2)
	case DownDirection:
		return spritesheet.SpriteXY(1+walking, 0)
	case UpDirection:
		return spritesheet.SpriteXY(1+walking, 3)
	// TODO FIXME edge case moment (initial entity state) or just dont use input mapping values lol
	case 0:
		return spritesheet.SpriteXY(1+walking, 0)
	}
	return nil
}

func DefaultPlayerSpriteFunc(e *Entity, sm *SpriteManager) *ebiten.Image {
	// TODO FIXME do better
	walking := int(e.state.walking)
	if walking != 0 {
		if walking%30 > 15 {
			walking = -1
		} else {
			walking = 1
		}
	}

	switch e.state.generalDirection {
	// TODO: make flexible variant
	case LeftDirection:
		return e.spritesheet.SpriteXY(1+walking, 1)
	case RightDirection:
		return e.spritesheet.SpriteXY(1+walking, 2)
	case DownDirection:
		return e.spritesheet.SpriteXY(1+walking, 0)
	case UpDirection:
		return e.spritesheet.SpriteXY(1+walking, 3)
	// TODO FIXME edge case moment (initial entity state) or just dont use input mapping values lol
	case 0:
		return e.spritesheet.SpriteXY(1+walking, 0)
	}
	return nil
}

func (e *Entity) Walk(direction int) {
	if e.state.walking == 0 {
		e.state.walking = 1
	}
	switch direction {
	// TODO FIXME dont use input mapping values
	case LeftDirection:
		e.Push(-e.speed, 0)
	case RightDirection:
		e.Push(e.speed, 0)
	case DownDirection:
		e.Push(0, e.speed)
	case UpDirection:
		e.Push(0, -e.speed)
	}

	e.state.generalDirection = direction
}

func BasicNPCBehavior(e *Entity, delta float64, state *StateManager) {
	if e.state.startMoving <= 0.0 && e.state.stopMoving <= 0.0 {
		e.state.startMoving = float64(DEFAULT_PRNG.IntRanged(0, 100)) / 10
		e.state.stopMoving = float64(DEFAULT_PRNG.IntRanged(0, 50)) / 10
		e.state.generalDirection = DEFAULT_PRNG.IntRanged(11, 14) // FIXME when generalDirection stops using input mapping values
		fmt.Println(e.state.generalDirection)
		return
	}
	if e.state.stopMoving > 0.0 {
		e.state.stopMoving -= delta * e.speed
		e.Walk(e.state.generalDirection)

		if e.state.walking != 0 {
			e.state.walking += 1.25 * e.speed
		}
		return
	}
	if e.state.startMoving > 0.0 {
		e.state.startMoving -= delta
		e.state.walking = 0
	}
}
