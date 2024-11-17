package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type EntityID uint64

const (
	EntityUnknown       EntityID = 0
	EntityDefaultPlayer EntityID = 1
)

type EntityKind uint64

const (
	EntityKindUnknown EntityKind = 0_00_000
	EntityKindPlayer  EntityKind = 1_00_000
	EntityKindNPC     EntityKind = 2_00_000
)

type EntityState struct {
	walking          float64
	generalDirection GeneralDirection
	startMoving      float64
	stopMoving       float64
}

type Entity struct {
	id        EntityID
	kind      EntityKind
	posX      float64
	posY      float64
	velocityX float64
	velocityY float64
	speed     float64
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

func (e *Entity) ShouldDraw(r *Matrix2D) bool {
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
	spritesheet := sm.Get(SpritesheetHuman)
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
	default:
		return spritesheet.SpriteXY(1+walking, 0)
	}
}

func DefaultPlayerSpriteFunc(e *Entity, sm *SpriteManager) *ebiten.Image {
	// TODO FIXME do better
	walking := int(e.state.walking)
	spritesheet := sm.Get(SpritesheetHuman)
	if walking != 0 {
		if walking%30 > 15 {
			walking = -1
		} else {
			walking = 1
		}
	}

	switch e.state.generalDirection {
	// TODO: make flexible variant
	case GeneralDirectionLeft:
		return spritesheet.SpriteXY(1+walking, 1)
	case GeneralDirectionRight:
		return spritesheet.SpriteXY(1+walking, 2)
	case GeneralDirectionDown:
		return spritesheet.SpriteXY(1+walking, 0)
	case GeneralDirectionUp:
		return spritesheet.SpriteXY(1+walking, 3)
	default:
		return spritesheet.SpriteXY(1+walking, 0)
	}
}

func (e *Entity) Walk(direction GeneralDirection) {
	if e.state.walking == 0 {
		e.state.walking = 1
	}
	switch direction {
	// TODO FIXME dont use input mapping values
	case GeneralDirectionLeft:
		e.Push(-e.speed, 0)
	case GeneralDirectionRight:
		e.Push(e.speed, 0)
	case GeneralDirectionDown:
		e.Push(0, -e.speed)
	case GeneralDirectionUp:
		e.Push(0, e.speed)
	}

	e.state.generalDirection = direction
}

func BasicNPCBehavior(e *Entity, delta float64, state *StateManager) {
	if e.state.startMoving <= 0.0 && e.state.stopMoving <= 0.0 {
		e.state.startMoving = float64(DefaultPRNG.IntRanged(0, 100)) / 10
		e.state.stopMoving = float64(DefaultPRNG.IntRanged(0, 50)) / 10
		e.state.generalDirection = RandomGeneralDirection()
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
