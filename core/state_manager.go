package core

type StateManager struct {
	world    WorldManager
	random   *RandomManager
	playerID EntityID
}

func NewStateManager() StateManager {
	return StateManager{}
}

func (sm *StateManager) SetPlayerEntity(id EntityID) {
	sm.playerID = id
}

func (sm *StateManager) PlayerEntity() *Entity {
	return sm.world.entities.Get(sm.playerID)
}
