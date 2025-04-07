package game

import "github.com/felixsu7/a-certain-roguelike-game/core"

const (
	EntityKindPlayer     core.EntityKind = 0x01_00
	EntityKindPlayerRed  core.EntityKind = EntityKindPlayer + 1
	EntityKindPlayerPink core.EntityKind = EntityKindPlayer + 2
	EntityKindPlayerBlue core.EntityKind = EntityKindPlayer + 3
	EntityKindPlayerCyan core.EntityKind = EntityKindPlayer + 4

	EntityKindNPC     core.EntityKind = 0x02_00
	EntityKindNPCRed  core.EntityKind = EntityKindNPC + 1
	EntityKindNPCPink core.EntityKind = EntityKindNPC + 2
	EntityKindNPCBlue core.EntityKind = EntityKindNPC + 3
	EntityKindNPCCyan core.EntityKind = EntityKindNPC + 4
)

// BehaviorFuncs

func DefaultPlayerBehaviorFunc(e *core.Entity, uc *core.Game) {
	if e.State.Walking != 0 {
		e.State.Walking += 0.4 * e.Speed
	}
}

func BasicNPCBehavior(e *core.Entity, uc *core.Game) {
	if e.State.StartMoving <= 0.0 && e.State.StopMoving <= 0.0 {
		e.State.StartMoving = float64(core.DefaultPRNG.IntRanged(0, 100)) / 10
		e.State.StopMoving = float64(core.DefaultPRNG.IntRanged(0, 50)) / 10
		e.State.GeneralDirection = core.RandomGeneralDirection()
		return
	}
	if e.State.StopMoving > 0.0 {
		e.State.StopMoving -= uc.Delta * e.Speed
		e.Walk(e.State.GeneralDirection)

		if e.State.Walking != 0 {
			e.State.Walking += 1.25 * e.Speed
		}
		return
	}
	if e.State.StartMoving > 0.0 {
		e.State.StartMoving -= uc.Delta
		e.State.Walking = 0
	}
}

// SpriteFuncs

func DefaultPlayerSpriteFunc(e *core.Entity, dc *core.Game) *core.EntityDrawDescriber {
	// TODO FIXME do better
	walking := int(e.State.Walking)
	kind := (int(e.Kind&core.EntityKindMinorMask) >> core.EntityKindMinorShift) - 1
	spritesheet := dc.Sprite.Spritesheet(core.SpritesheetHuman)
	if walking != 0 {
		if walking%30 > 15 {
			walking = -1
		} else {
			walking = 1
		}
	}

	walking += 1 + (kind * 3)
	direction := 0
	switch e.State.GeneralDirection {
	// TODO: make flexible variant
	case core.GeneralDirectionLeft:
		direction = 1
	case core.GeneralDirectionRight:
		direction = 2
	case core.GeneralDirectionDown:
		direction = 0
	case core.GeneralDirectionUp:
		direction = 3
	}
	return &core.EntityDrawDescriber{
		Source: spritesheet.Sprite(walking, direction),
		PosX:   e.Pos.X,
		PosY:   e.Pos.Y,
	}
}

func DefaultNPCSpriteFunc(e *core.Entity, dc *core.Game) *core.EntityDrawDescriber {
	// TODO FIXME do better
	walking := int(e.State.Walking)
	kind := (int(e.Kind&core.EntityKindMinorMask) >> core.EntityKindMinorShift) - 1
	spritesheet := dc.Sprite.Spritesheet(core.SpritesheetHuman)
	if walking != 0 {
		if walking%30 > 15 {
			walking = -1
		} else {
			walking = 1
		}
	}

	walking += 1 + (kind * 3)
	direction := 0
	switch e.State.GeneralDirection {
	// TODO: make flexible variant
	case core.GeneralDirectionLeft:
		direction = 1
	case core.GeneralDirectionRight:
		direction = 2
	case core.GeneralDirectionDown:
		direction = 0
	case core.GeneralDirectionUp:
		direction = 3
	}
	return &core.EntityDrawDescriber{
		Source: spritesheet.Sprite(walking, direction),
		PosX:   e.Pos.X,
		PosY:   e.Pos.Y,
	}
}

// BoundingBoxFuncs

func HumanBoundingBoxFunc(e *core.Entity, uc *core.Game) core.AABB {
	return core.AABB{
		Center: core.Vector2D{
			// TODO FIXME this was suppposed to be centered already...
			X: e.Pos.X + 0.5, Y: e.Pos.Y - 0.5,
		},
		Radius: core.Vector2D{
			// TODO FIXME y is currently hacky fixed.
			X: 0.4, Y: 0.4999,
		},
	}
}

// Helpers
func HelperMakeNPCEntity(kind core.EntityKind, pos core.Vector2D) core.Entity {
	return core.Entity{
		Pos:   pos,
		Kind:  kind,
		State: core.EntityState{},
		Speed: float64(core.DefaultPRNG.IntRanged(0, 20)) / 10,
	}
}

func HelperMakePlayer(kind core.EntityKind, speed float64) core.Entity {
	return core.Entity{
		Pos: core.Vector2D{
			X: 0, // float64(em.counter),
			Y: 0, // float64(em.counter),
		},
		Kind:  kind,
		State: core.EntityState{},
		Speed: speed,
	}
}
