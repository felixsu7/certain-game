package core

type BehaviorFunc func(*Entity, *UpdatingContext)
type SpriteFunc func(*Entity, *DrawingContext) *EntityDrawDescriber
type BoundingBoxFunc func(*Entity, *UpdatingContext) Box

// BehaviorFuncs

func DefaultPlayerBehaviorFunc(e *Entity, uc *UpdatingContext) {
	if e.state.walking != 0 {
		e.state.walking += 0.4 * e.speed
	}
}

func BasicNPCBehavior(e *Entity, uc *UpdatingContext) {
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

// SpriteFuncs

func DefaultPlayerSpriteFunc(e *Entity, dc *DrawingContext) *EntityDrawDescriber {
	// TODO FIXME do better
	walking := int(e.state.walking)
	kind := (int(e.kind&EntityKindMinorMask) >> EntityKindMinorShift) - 1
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
	return &EntityDrawDescriber{source: spritesheet.Sprite(walking, direction),
		posX: e.pos.x,
		posY: e.pos.y}

}

func DefaultNPCSpriteFunc(e *Entity, dc *DrawingContext) *EntityDrawDescriber {
	// TODO FIXME do better
	walking := int(e.state.walking)
	kind := (int(e.kind&EntityKindMinorMask) >> EntityKindMinorShift) - 1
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
		source: spritesheet.Sprite(walking, direction),
		posX:   e.pos.x,
		posY:   e.pos.y,
	}
}

// BoundingBoxFuncs

func HumanBoundingBoxFunc(e *Entity, uc *UpdatingContext) Box {
	return Box{
		Point{
			e.pos.x, e.pos.y,
		},
		Point{
			e.pos.x + 1, e.pos.y - 1,
		},
	}
}
