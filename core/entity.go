package core

type EntityID uint64

/*
EntityKind First 48 bits are misc data (split into 3 fields of 2 bytes), middle 8 bits is the major kind, and last 8 bits is the minor kind, you apply the mask first then shift it.
*/
type EntityKind uint64

const (
	EntityKindMiscMaskFirst  EntityKind = 0xFFFF_0000_0000_00_00
	EntityKindMiscMaskSecond EntityKind = 0x0000_FFFF_0000_00_00
	EntityKindMiscMaskThird  EntityKind = 0x0000_0000_FFFF_00_00
	EntityKindMinorMask      EntityKind = 0x0000_0000_0000_00_FF
	EntityKindMajorMask      EntityKind = 0x0000_0000_0000_FF_00

	EntityKindMiscShiftFirst  int = 48
	EntityKindMiscShiftSecond int = 32
	EntityKindMiscShiftThird  int = 16
	EntityKindMinorShift      int = 0
	EntityKindMajorShift      int = 8

	EntityKindUnknown EntityKind = 0x0000_0000_0000_00_00
)

const (
	EntityUnknown       EntityID = 0
	EntityDefaultPlayer EntityID = 1
)

type Entity struct {
	Id    EntityID
	Kind  EntityKind
	Pos   Vector2D
	Vel   Vector2D
	Speed float64
	// TODO how do you make this flexible?
	State EntityState
}

type EntityState struct {
	Walking          float64
	GeneralDirection GeneralDirection
	StartMoving      float64
	StopMoving       float64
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

func (e *Entity) ShouldDraw(visibleRegion *Matrix2x2) bool {
	// TODO FIXME for now...
	return true
}

func (e *Entity) Move(dx, dy float64) {
	e.Pos.X += dx
	e.Pos.Y += dy
}

func (e *Entity) Push(dx, dy float64) {
	e.Vel.X += dx
	e.Vel.Y += dy
}

func (e *Entity) Walk(direction GeneralDirection) {
	if e.State.Walking == 0 {
		e.State.Walking = 1
	}

	switch direction {
	// TODO FIXME dont use input mapping values
	case GeneralDirectionLeft:
		e.Push(-e.Speed, e.Speed)
	case GeneralDirectionRight:
		e.Push(e.Speed, -e.Speed)
	case GeneralDirectionDown:
		e.Push(e.Speed, e.Speed)
	case GeneralDirectionUp:
		e.Push(-e.Speed, -e.Speed)
	case GeneralDirectionNone:
		e.Push(0, 0)
	}

	e.State.GeneralDirection = direction
}
