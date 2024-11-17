package core

// TODO find ideal values
// TODO move all physics related stuff into here
const (
	DefaultFriction = 100 // TODO this should be varied per entity (like ice or rocky tiles)
)

type GeneralDirection int

const (
	GeneralDirectionDown  GeneralDirection = 1
	GeneralDirectionLeft  GeneralDirection = 2
	GeneralDirectionUp    GeneralDirection = 3
	GeneralDirectionRight GeneralDirection = 4
)

func RandomGeneralDirection() GeneralDirection {
	return GeneralDirection(DefaultPRNG.IntRanged(1, 4))
}

type PhysicsManager struct {
	time *TimeManager
}

func NewPhysicsManager() PhysicsManager {
	return PhysicsManager{}
}

// TODO FIXME
func (em *EntityManager) UpdateEntity(e *Entity, dt float64, sm *StateManager) {
	defer em.SpecialBehavior(e, dt, sm)
	/* TODO FIXME
	if !e.hasDefaultBehavior {
		return
	}
	*/

	// TODO make the speed limit and friction vary on different kinds of entities
	// friction := sm.world.tiles.GetFriction(e.posX, e.posY)
	e.posX += e.velocityX * dt
	e.posY += e.velocityY * dt

	e.velocityX = DecayToZero(e.velocityX, (DefaultFriction)*dt*e.speed)
	e.velocityY = DecayToZero(e.velocityY, (DefaultFriction)*dt*e.speed)

	/*
		if e.state.walking != 0 {
			e.state.walking += 10 * e.speed
		}
	*/

}
