package core

const (
	Friction   = 10 // TODO this should be varied (like ice or rocky tiles)
	SpeedLimit = 5.0
)

type PhysicsManager struct {
	time *TimeManager
}

func NewPhysicsManager() PhysicsManager {
	return PhysicsManager{}
}
