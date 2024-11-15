package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type EntityManager struct {
	storage       map[int]*Entity
	counter       int
	coordScale    float64
	behaviorFuncs map[int]func(*Entity, float64, *StateManager)
	spriteFuncs   map[int]func(*Entity, *SpriteManager) *ebiten.Image
}

func NewEntityManager() EntityManager {
	return EntityManager{
		storage: make(map[int]*Entity),
		//		coordScale:    1.0,
		behaviorFuncs: make(map[int]func(*Entity, float64, *StateManager)),
		spriteFuncs:   make(map[int]func(*Entity, *SpriteManager) *ebiten.Image),
	}
}

func (em *EntityManager) SetBehaviorFunc(kind int, bf func(*Entity, float64, *StateManager)) {
	em.behaviorFuncs[kind] = bf
}

func (em *EntityManager) SetSpriteFunc(kind int, sf func(*Entity, *SpriteManager) *ebiten.Image) {
	em.spriteFuncs[kind] = sf
}

func (em *EntityManager) SpecialBehavior(e *Entity, dt float64, sm *StateManager) {
	if behavior, exists := em.behaviorFuncs[e.kind]; exists {
		behavior(e, dt, sm)
	}
}

func (em *EntityManager) Add(e *Entity) int {
	if _, exists := em.storage[em.counter]; exists {
		em.counter = len(em.storage)
	}
	e.id = em.counter
	em.storage[em.counter] = e
	em.counter++
	return em.counter - 1
}

func (em *EntityManager) Set(e *Entity, id int) {
	e.id = id
	em.storage[id] = e
}

func (em *EntityManager) Get(id int) *Entity {
	return em.storage[id]
}

func (em *EntityManager) Remove(id int) {
	em.storage[id].id = -1
	delete(em.storage, id)
}

func (em EntityManager) Count() int {
	return len(em.storage)
}

func (em *EntityManager) Update(dt float64, sm *StateManager) {
	for _, entity := range em.storage {
		em.UpdateEntity(entity, dt, sm)
	}
}

func (em EntityManager) DrawEntity(e *Entity, dm *DrawManager) {
	sprite := em.spriteFuncs[e.kind](e, dm.sprites)
	dm.DrawImage(sprite, e.posX*em.coordScale, e.posY*em.coordScale)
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
			em.DrawEntity(entity, dm)
		}

	}
}
