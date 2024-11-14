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
