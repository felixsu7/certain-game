package core

type EntityID uint64

const (
	EntityUnknown       EntityID = 0
	EntityDefaultPlayer EntityID = 1
)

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
