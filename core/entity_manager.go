package core

type EntityManager struct {
	storage map[int]*Entity
	counter int
}

func NewEntityManager() EntityManager {
	return EntityManager{
		storage: make(map[int]*Entity),
	}
}

func (e *EntityManager) Add(entity *Entity) int {
	if _, exists := e.storage[e.counter]; exists {
		e.counter = len(e.storage)
	}
	e.storage[e.counter] = entity
	e.counter++
	return e.counter - 1
}

func (e *EntityManager) Set(entity *Entity, id int) {
	e.storage[id] = entity
}

func (e *EntityManager) Get(id int) *Entity {
	return e.storage[id]
}

func (e *EntityManager) Remove(id int) {
	delete(e.storage, id)
}

func (e *EntityManager) Update(t *TimeManager) {
	for _, entity := range e.storage {
		entity.Update()
	}
}

func (e *EntityManager) Draw(w *WindowManager) {
	for _, entity := range e.storage {
		entity.Draw(w)
	}
}
