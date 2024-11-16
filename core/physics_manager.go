package core

// TODO find ideal values
// TODO move all physics related stuff into here
const (
	DefaultFriction   = 5  // TODO this should be varied per entity (like ice or rocky tiles)
	DefaultSpeedLimit = 10 // TODO this too i think
)

type GeneralDirection int

type Position struct {
	posX float64
	posY float64
}

func (e *Position) Move(x, y float64) {
	e.posX += x
	e.posY += y
}

type AbilityPhysics struct {
	Position
	velocityX float64
	velocityY float64
	friction  float64
	speed     float64
}

func (e *AbilityPhysics) Push(x, y float64) {
	e.velocityX += x
	e.velocityY += y
}

const (
	DirectionDown  GeneralDirection = 1
	DirectionLeft  GeneralDirection = 2
	DirectionUp    GeneralDirection = 3
	DirectionRight GeneralDirection = 4
)

type PhysicsManager struct {
	time *TimeManager
}

func NewPhysicsManager() PhysicsManager {
	return PhysicsManager{}
}
