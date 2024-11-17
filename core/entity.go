package core

type EntityID uint64

const (
	EntityUnknown       EntityID = 0
	EntityDefaultPlayer EntityID = 1
)

type EntityKind uint64

const (
	EntityKindUnknown    EntityKind = 10_00_0000
	EntityKindPlayerRed  EntityKind = 11_01_0000
	EntityKindPlayerPink EntityKind = 11_02_0000
	EntityKindPlayerBlue EntityKind = 11_03_0000
	EntityKindPlayerCyan EntityKind = 11_04_0000
	EntityKindNPCRed     EntityKind = 12_01_0000
	EntityKindNPCPink    EntityKind = 12_02_0000
	EntityKindNPCBlue    EntityKind = 12_03_0000
	EntityKindNPCCyan    EntityKind = 12_04_0000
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

func DefaultNPCSpriteFunc(e *Entity, dc *DrawContext) *EntityDrawDescriber {
	// TODO FIXME do better
	walking := int(e.state.walking)
	kind := int(e.kind-EntityKindNPCRed) / 1_0000
	spritesheet := dc.sprites.Get(SpritesheetHuman)
	if walking != 0 {
		if walking%30 > 15 {
			walking = -1
		} else {
			walking = 1
		}
	}

	walking += 1 + (kind * 3)
	direction := 0
	switch e.state.generalDirection {
	// TODO: make flexible variant
	case GeneralDirectionLeft:
		direction = 1
	case GeneralDirectionRight:
		direction = 2
	case GeneralDirectionDown:
		direction = 0
	case GeneralDirectionUp:
		direction = 3
	}
	return &EntityDrawDescriber{
		source: spritesheet.SpriteXY(walking, direction),
		posX:   e.posX,
		posY:   e.posY,
	}
}

func DefaultPlayerBehaviorFunc(e *Entity, uc *UpdateContext) {
	if e.state.walking != 0 {
		e.state.walking += 0.4 * e.speed
	}
}

func DefaultPlayerSpriteFunc(e *Entity, dc *DrawContext) *EntityDrawDescriber {
	// TODO FIXME do better
	walking := int(e.state.walking)
	kind := int(e.kind-EntityKindPlayerRed) / 1_0000
	spritesheet := dc.sprites.Get(SpritesheetHuman)
	if walking != 0 {
		if walking%30 > 15 {
			walking = -1
		} else {
			walking = 1
		}
	}

	walking += 1 + (kind * 3)
	direction := 0
	switch e.state.generalDirection {
	// TODO: make flexible variant
	case GeneralDirectionLeft:
		direction = 1
	case GeneralDirectionRight:
		direction = 2
	case GeneralDirectionDown:
		direction = 0
	case GeneralDirectionUp:
		direction = 3
	}
	return &EntityDrawDescriber{source: spritesheet.SpriteXY(walking, direction),
		posX: e.posX,
		posY: e.posY}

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

func BasicNPCBehavior(e *Entity, uc *UpdateContext) {
	if e.state.startMoving <= 0.0 && e.state.stopMoving <= 0.0 {
		e.state.startMoving = float64(DefaultPRNG.IntRanged(0, 100)) / 10
		e.state.stopMoving = float64(DefaultPRNG.IntRanged(0, 50)) / 10
		e.state.generalDirection = RandomGeneralDirection()
		return
	}
	if e.state.stopMoving > 0.0 {
		e.state.stopMoving -= uc.delta * e.speed
		e.Walk(e.state.generalDirection)

		if e.state.walking != 0 {
			e.state.walking += 1.25 * e.speed
		}
		return
	}
	if e.state.startMoving > 0.0 {
		e.state.startMoving -= uc.delta
		e.state.walking = 0
	}
}
