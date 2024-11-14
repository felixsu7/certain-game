package core

type StateManager struct {
	world    WorldManager
	entities map[int]any // TODO FIXME WARNING dont use this yet
}

func NewStateManager() StateManager {
	return StateManager{
		entities: make(map[int]any),
	}
}

func (s *StateManager) GetEntityState(id int) any {
	return s.entities[id]
}

func (s *StateManager) SetEntityState(id int, state *any) {
	s.entities[id] = state
}
