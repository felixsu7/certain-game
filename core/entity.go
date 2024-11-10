package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

const VELOCITY_DECAY = 0.05
const MAX_VELOCITY = 0.2
const DEFAULT_ACCEL = 0.05

type EntityState struct {
	walking   int
	direction int
}

type Entity struct {
	kind       int
	x          float64
	y          float64
	velocity_x float64
	velocity_y float64
	accel_x    float64
	accel_y    float64
	sprites    *Spritesheet
	state      EntityState
}

func NewEntity(x, y float64, sprites *Spritesheet) Entity {
	return Entity{
		x:       x,
		y:       y,
		sprites: sprites,
		state:   EntityState{},
	}
}

func (e Entity) Draw(w *WindowManager) {
	w.DrawImage(e.Sprite(), e.x-float64(e.sprites.sprite_width)/2, e.y-float64(e.sprites.sprite_height)/2, ENTITY_LAYER)

	// w.DrawImage(e.Sprite(), e.x, e.y, ENTITY_LAYER)
}

func (e *Entity) Update() {
	e.velocity_x = ClampFloat(e.velocity_x+e.accel_x, -MAX_VELOCITY, MAX_VELOCITY)
	e.velocity_y = ClampFloat(e.velocity_y+e.accel_y, -MAX_VELOCITY, MAX_VELOCITY)

	e.x += e.velocity_x * TILE_SIZE
	e.y += e.velocity_y * TILE_SIZE

	e.velocity_x = DecayToZero(e.velocity_x, VELOCITY_DECAY)
	e.velocity_y = DecayToZero(e.velocity_y, VELOCITY_DECAY)

	e.accel_x = 0
	e.accel_y = 0

}

func (e *Entity) UpdateAnimation() {
	if e.state.walking != 0 {
		e.state.walking++
		if e.state.walking > 4 {
			e.state.walking = 1

		}
	}
}

func (e *Entity) Push(x, y float64) {
	e.accel_x += x
	e.accel_y += y
}

func (e Entity) Sprite() *ebiten.Image {
	walking := e.state.walking
	switch walking {
	case 1:
		walking = -1
	case 2:
		walking = 0
	case 3:
		walking = 1
	case 4:
		walking = 0
	}

	switch e.state.direction {
	// TODO: make flexible variant
	case LEFT:
		return e.sprites.SpriteXY(1+walking, 1)
	case RIGHT:
		return e.sprites.SpriteXY(1+walking, 2)
	case DOWN:
		return e.sprites.SpriteXY(1+walking, 0)
	case UP:
		return e.sprites.SpriteXY(1+walking, 3)
	}
	return nil
}

func (e *Entity) Walk(direction int) {
	switch direction {
	case LEFT:
		e.Push(-DEFAULT_ACCEL, 0)
	case RIGHT:
		e.Push(DEFAULT_ACCEL, 0)
	case DOWN:
		e.Push(0, DEFAULT_ACCEL)
	case UP:
		e.Push(0, -DEFAULT_ACCEL)
	}

	e.state.direction = direction
}
