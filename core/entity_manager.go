package core

type EntityManager struct {
	storage    map[int]*Entity
	counter    uint64
	coordScale float64
}

func NewEntityManager() EntityManager {
	return EntityManager{
		storage: make(map[int]*Entity),
		//		coordScale:    1.0,
	}
}

func (em *EntityManager) Add(e Entity) EntityID {
	if existing := em.Get(EntityID(em.counter)); existing != nil {
		em.counter = uint64(len(em.storage))
	}

	e.SetID(EntityID(em.counter))
	em.set(&e)
	em.counter++
	return EntityID(em.counter - 1)
}

func (em *EntityManager) set(e *Entity) {
	em.storage[int((*e).ID())] = e
}

func (em *EntityManager) Get(id EntityID) *Entity {
	return em.storage[int(id)]
}

func (em *EntityManager) Remove(id EntityID) {
	delete(em.storage, int(id))
}

func (em EntityManager) Count() int {
	return len(em.storage)
}

func (em *EntityManager) Update(dt float64, sm *StateManager) {
	for _, entity := range em.storage {
		if u, ok := (*entity).(Updatable); ok {
			u.Update(sm, dt)
		}
	}
}

func (em *EntityManager) Draw(dm *DrawManager, sm *SpriteManager) {
	for _, entity := range em.storage {
		if true { // TODO culling
			if d, ok := (*entity).(Drawable); ok {
				d.Draw(dm, sm)
			}
		}

	}
}
