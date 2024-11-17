package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type EntityManager struct {
	storage       map[EntityID]*Entity
	counter       uint64
	coordScale    float64
	behaviorFuncs map[EntityKind]func(*Entity, float64, *StateManager)
	spriteFuncs   map[EntityKind]func(*Entity, *SpriteManager) *ebiten.Image
}

func NewEntityManager() EntityManager {
	return EntityManager{
		storage: make(map[EntityID]*Entity),
		//		coordScale:    1.0,
		behaviorFuncs: make(map[EntityKind]func(*Entity, float64, *StateManager)),
		spriteFuncs:   make(map[EntityKind]func(*Entity, *SpriteManager) *ebiten.Image),
		counter:       1,
	}
}

func (em *EntityManager) SetBehaviorFunc(kind EntityKind, bf func(*Entity, float64, *StateManager)) {
	em.behaviorFuncs[kind] = bf
}

func (em *EntityManager) SetSpriteFunc(kind EntityKind, sf func(*Entity, *SpriteManager) *ebiten.Image) {
	em.spriteFuncs[kind] = sf
}

func (em *EntityManager) SpecialBehavior(e *Entity, dt float64, sm *StateManager) {
	if behavior, exists := em.behaviorFuncs[e.kind]; exists {
		behavior(e, dt, sm)
	}
}

func (em *EntityManager) Add(e *Entity) EntityID {
	if _, exists := em.storage[EntityID(em.counter)]; exists {
		em.counter = uint64(len(em.storage))
	}
	e.id = EntityID(em.counter)
	em.storage[EntityID(em.counter)] = e
	em.counter++
	return EntityID(em.counter - 1)
}

func (em *EntityManager) Set(e *Entity, id EntityID) {
	e.id = id
	em.storage[id] = e
}

func (em *EntityManager) Get(id EntityID) *Entity {
	return em.storage[id]
}

func (em *EntityManager) Remove(id EntityID) {
	em.storage[id].id = 0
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

func (em EntityManager) DrawEntity(e *Entity, dm *DrawManager, sm *SpriteManager) {
	sprite := em.spriteFuncs[e.kind](e, sm)
	dm.DrawImage(sprite, e.posX*em.coordScale, e.posY*em.coordScale)
}

func (em *EntityManager) Draw(dm *DrawManager, sm *SpriteManager) {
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
			em.DrawEntity(entity, dm, sm)
		}

	}
}
