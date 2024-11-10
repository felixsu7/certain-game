package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	FRICTION    = 0.05
	SPEED_LIMIT = 0.2
)

type Entity interface {
	Update(*Game)
	Draw(*WindowManager)
	ShouldDraw(*Matrix2D) bool
}

type EntityState struct {
	walking   float64
	direction int
}

type DefaultEntity struct {
	kind        int
	x           float64
	y           float64
	velocity_x  float64
	velocity_y  float64
	accel_x     float64
	accel_y     float64
	speed       float64
	spritesheet *Spritesheet
	state       EntityState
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

func (e DefaultEntity) Draw(w *WindowManager) {
	w.DrawImage(e.Sprite(), e.x-float64(e.spritesheet.sprite_width)/2, e.y-float64(e.spritesheet.sprite_height)/2, ENTITY_LAYER)

	// w.DrawImage(e.Sprite(), e.x, e.y, ENTITY_LAYER)
}

func (e *DefaultEntity) Update(g *Game) {
	e.velocity_x = ClampFloat(e.velocity_x+e.accel_x, -SPEED_LIMIT, SPEED_LIMIT)
	e.velocity_y = ClampFloat(e.velocity_y+e.accel_y, -SPEED_LIMIT, SPEED_LIMIT)

	e.x += e.velocity_x * TILE_SIZE
	e.y += e.velocity_y * TILE_SIZE

	e.velocity_x = DecayToZero(e.velocity_x, FRICTION)
	e.velocity_y = DecayToZero(e.velocity_y, FRICTION)

	e.accel_x = 0
	e.accel_y = 0

	if e.state.walking != 0 {
		e.state.walking += 10 * e.speed
	}

}

func (e DefaultEntity) ShouldDraw(r *Matrix2D) bool {
	// TODO FIXME for now...
	return true
}

// TODO
/*
func (e *DefaultEntity) UpdateAnimation() {
	if e.state.walking != 0 {
		e.state.walking++
		if e.state.walking > 89 {
			e.state.walking = 1

		}
	}
}
*/

func (e *DefaultEntity) Push(x, y float64) {
	e.accel_x += x
	e.accel_y += y
}

func (e DefaultEntity) Sprite() *ebiten.Image {
	// TODO FIXME do better
	walking := int(e.state.walking)
	if walking != 0 {
		if walking%30 > 15 {
			walking = -1
		} else {
			walking = 1
		}
	}
	/*
		switch walking {
		case 0:
			walking = 0
		case 1:
			walking = -1
		case 2:
			walking = 1
		}
	*/

	switch e.state.direction {
	// TODO: make flexible variant
	case LEFT:
		return e.spritesheet.SpriteXY(1+walking, 1)
	case RIGHT:
		return e.spritesheet.SpriteXY(1+walking, 2)
	case DOWN:
		return e.spritesheet.SpriteXY(1+walking, 0)
	case UP:
		return e.spritesheet.SpriteXY(1+walking, 3)
	}
	return nil
}

func (e *DefaultEntity) Walk(direction int) {
	if e.state.walking == 0 {
		e.state.walking = 1
	}
	switch direction {
	case LEFT:
		e.Push(-e.speed, 0)
	case RIGHT:
		e.Push(e.speed, 0)
	case DOWN:
		e.Push(0, e.speed)
	case UP:
		e.Push(0, -e.speed)
	}

	e.state.direction = direction
}
