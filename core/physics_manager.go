package core

// TODO find ideal values
// TODO move all physics related stuff into here
const (
	DefaultFriction   = 5  // TODO this should be varied per entity (like ice or rocky tiles)
	DefaultSpeedLimit = 10 // TODO this too i think
)

type PhysicsManager struct {
	time *TimeManager
}

func NewPhysicsManager() PhysicsManager {
	return PhysicsManager{}
}

// TODO FIXME
func (em *EntityManager) UpdateEntity(e *Entity, dt float64, sm *StateManager) {
	defer em.SpecialBehavior(e, dt, sm)
	if !e.hasDefaultBehavior {
		return
	}

	// TODO make the speed limit and friction vary on different kinds of entities

	e.velocityX = ClampFloat(e.velocityX, -e.speedLimit, e.speedLimit)
	e.velocityY = ClampFloat(e.velocityY, -e.speedLimit, e.speedLimit)

	e.posX += e.velocityX * dt
	e.posY += e.velocityY * dt

	e.velocityX = DecayToZero(e.velocityX, e.friction*dt)
	e.velocityY = DecayToZero(e.velocityY, e.friction*dt)

	/*
		if e.state.walking != 0 {
			e.state.walking += 10 * e.speed
		}
	*/

}
