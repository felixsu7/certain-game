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

func (em *EntityManager) Add(e *Entity) int {
	if _, exists := em.storage[em.counter]; exists {
		em.counter = len(em.storage)
	}
	em.storage[em.counter] = e
	em.counter++
	return em.counter - 1
}

func (em *EntityManager) Set(e *Entity, id int) {
	em.storage[id] = e
}

func (em *EntityManager) Get(id int) *Entity {
	return em.storage[id]
}

func (em *EntityManager) Remove(id int) {
	delete(em.storage, id)
}

func (em *EntityManager) Update(g *Game) {
	for _, entity := range em.storage {
		entity.Update(g)
	}
}

func (em *EntityManager) Draw(w *WindowManager) {
	// TODO: render entities into a texture like what tile manager does
	// TODO: good enough for now
	visible_region := w.VisibleRegion()

	for _, entity := range em.storage {
		/*
			sprite_width, sprite_height := float64(entity.spritesheet.sprite_width), float64(entity.spritesheet.sprite_height)
			if entity.x+sprite_width < visible_region.x0 || entity.x > visible_region.x1 || entity.y+sprite_height < visible_region.y0 || entity.y > visible_region.y1 {
				continue
			}
		*/
		if entity.ShouldDraw(&visible_region) {
			entity.Draw(w)
		}

	}
}
