package core

type EntityManager struct {
	storage    map[int]*Entity
	counter    int
	coordScale float64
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

func (em *EntityManager) Update(delta float64) {
	for _, entity := range em.storage {
		em.UpdateEntity(entity, delta)
	}
}

// TODO move regular movement into the physics manager
func (em *EntityManager) UpdateEntity(e *Entity, delta float64) {
	e.velocityX = ClampFloat(e.velocityX, -SpeedLimit, SpeedLimit)
	e.velocityY = ClampFloat(e.velocityY, -SpeedLimit, SpeedLimit)

	e.posX += e.velocityX * delta
	e.posY += e.velocityY * delta

	e.velocityX = DecayToZero(e.velocityX, Friction*delta)
	e.velocityY = DecayToZero(e.velocityY, Friction*delta)

	if e.state.walking != 0 {
		e.state.walking += 10 * e.speed
	}

}

func (em EntityManager) DrawEntity(e Entity, dm *DrawManager) {
	dm.DrawImage(e.Sprite(), e.posX*em.coordScale, e.posY*em.coordScale)
}

func (em *EntityManager) Draw(dm *DrawManager) {
	// TODO: render entities into a texture like what tile manager does
	// TODO: good enough for now
	visibleRegion := dm.VisibleRegion()

	for _, entity := range em.storage {
		/*
			sprite_width, sprite_height := float64(entity.spritesheet.sprite_width), float64(entity.spritesheet.sprite_height)
			if entity.x+sprite_width < visible_region.x0 || entity.x > visible_region.x1 || entity.y+sprite_height < visible_region.y0 || entity.y > visible_region.y1 {
				continue
			}
		*/
		if entity.ShouldDraw(&visibleRegion) {
			em.DrawEntity(*entity, dm)
		}

	}
}
