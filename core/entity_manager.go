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
	// TODO: render entities into a texture like what tile manager does
	// TODO: good enough for now
	visible_region := w.VisibleRegion()

	for _, entity := range e.storage {
		sprite_width, sprite_height := float64(entity.sprites.sprite_width), float64(entity.sprites.sprite_height)
		if entity.x+sprite_width < visible_region.x0 || entity.x > visible_region.x1 || entity.y+sprite_height < visible_region.y0 || entity.y > visible_region.y1 {
			continue
		}

		entity.Draw(w)

	}
}
