package core

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
)

const VELOCITY_DECAY = 0.2
const MAX_VELOCITY = 1.25
const DEFAULT_ACCEL = 0.3

type ActorState struct {
	walking   int
	direction int
}

type Actor struct {
	x          float64
	y          float64
	velocity_x float64
	velocity_y float64
	accel_x    float64
	accel_y    float64
	sprites    *Spritesheet
	state      ActorState
}

func (a *Actor) Update() {
	a.velocity_x = Clamp(a.velocity_x+a.accel_x, -MAX_VELOCITY, MAX_VELOCITY)
	a.velocity_y = Clamp(a.velocity_y+a.accel_y, -MAX_VELOCITY, MAX_VELOCITY)

	a.x += a.velocity_x
	a.y += a.velocity_y

	a.velocity_x = DecayToZero(a.velocity_x, VELOCITY_DECAY)
	a.velocity_y = DecayToZero(a.velocity_y, VELOCITY_DECAY)

	a.accel_x = 0
	a.accel_y = 0

}

func (a *Actor) UpdateAnimation() {
	if a.state.walking != 0 {
		a.state.walking++
		if a.state.walking > 4 {
			a.state.walking = 1

		}
	}
}

func (a *Actor) Push(x, y float64) {
	a.accel_x += x
	a.accel_y += y
}

func (a Actor) Sprite() *ebiten.Image {
	walking := a.state.walking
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
	fmt.Println(walking)

	switch a.state.direction {
	case LEFT:
		return a.sprites.SpriteXY(7+walking, 1)
	case RIGHT:
		return a.sprites.SpriteXY(7+walking, 2)
	case DOWN:
		return a.sprites.SpriteXY(7+walking, 0)
	case UP:
		return a.sprites.SpriteXY(7+walking, 3)
	}
	return nil
}

func (a *Actor) Walk(direction int) {
	switch direction {
	case LEFT:
		a.Push(-DEFAULT_ACCEL, 0)
	case RIGHT:
		a.Push(DEFAULT_ACCEL, 0)
	case DOWN:
		a.Push(0, DEFAULT_ACCEL)
	case UP:
		a.Push(0, -DEFAULT_ACCEL)
	}

	a.state.direction = direction
}
