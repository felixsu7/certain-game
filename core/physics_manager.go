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
func (pm *PhysicsManager) UpdateEntity(e *Entity, uc *UpdateContext) {
	// TODO make the speed limit and friction vary on different kinds of entities
	// friction := sm.world.tiles.GetFriction(e.posX, e.posY)
	e.posX += e.velocityX * uc.delta
	e.posY += e.velocityY * uc.delta

	e.velocityX = DecayToZero(e.velocityX, (DefaultFriction)*uc.delta*e.speed)
	e.velocityY = DecayToZero(e.velocityY, (DefaultFriction)*uc.delta*e.speed)
}
