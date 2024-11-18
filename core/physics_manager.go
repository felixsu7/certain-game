package core

// TODO find ideal values
// TODO move all physics related stuff into here
const (
	DefaultFriction = 100 // TODO this should be varied per entity (like ice or rocky tiles)
)

type GeneralDirection uint

const (
	GeneralDirectionDown  GeneralDirection = 0
	GeneralDirectionLeft  GeneralDirection = 1
	GeneralDirectionUp    GeneralDirection = 2
	GeneralDirectionRight GeneralDirection = 3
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

func (pm *PhysicsManager) UpdateEntity(e *Entity, uc *UpdatingContext) {
	// TODO make the speed limit and friction vary on different kinds of entities
	// friction := sm.world.tiles.GetFriction(e.posX, e.posY)
	e.posX += e.velocityX * uc.delta
	e.posY += e.velocityY * uc.delta

	e.velocityX = DecayToZero(e.velocityX, (DefaultFriction)*uc.delta*e.speed)
	e.velocityY = DecayToZero(e.velocityY, (DefaultFriction)*uc.delta*e.speed)
}
