package core

type StateManager struct {
	world WorldManager
}

func NewStateManager() StateManager {
	return StateManager{}
}
