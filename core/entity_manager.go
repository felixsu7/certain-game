package core

import (
	"log"
)

type EntityManager struct {
	storage       map[EntityID]*Entity
	counter       uint64
	coordScale    float64
	behaviorFuncs map[EntityKind]func(*Entity, *UpdateContext)
	spriteFuncs   map[EntityKind]func(*Entity, *DrawContext) *EntityDrawDescriber
}

func NewEntityManager() EntityManager {
	return EntityManager{
		storage: make(map[EntityID]*Entity),
		//		coordScale:    1.0,
		behaviorFuncs: make(map[EntityKind]func(*Entity, *UpdateContext)),
		spriteFuncs:   make(map[EntityKind]func(*Entity, *DrawContext) *EntityDrawDescriber),
		counter:       1,
	}
}

func (em *EntityManager) SetEntityKindFuncs(kind EntityKind, bf func(*Entity, *UpdateContext), sf func(*Entity, *DrawContext) *EntityDrawDescriber) {
	em.behaviorFuncs[kind] = bf
	em.spriteFuncs[kind] = sf
}

func (em *EntityManager) SpecialBehavior(e *Entity, uc *UpdateContext) {
	if behavior, exists := em.behaviorFuncs[e.kind]; exists {
		behavior(e, uc)
	}
}

func (em *EntityManager) Add(e *Entity) EntityID {
	if _, exists := em.storage[EntityID(em.counter)]; exists {
		log.Fatal("this should not happen!")
	}
	e.id = EntityID(em.counter)
	em.storage[EntityID(em.counter)] = e
	em.counter++
	return EntityID(em.counter - 1)
}

func (em *EntityManager) Set(e *Entity, id EntityID) {
	if _, ok := em.storage[id]; ok {
		log.Fatalf("attempted to set id %d into an existing entity! (%#v)", id, e)
	}
	e.id = id
	em.storage[id] = e
}

func (em *EntityManager) Get(id EntityID) *Entity {
	e, ok := em.storage[id]
	if !ok {
		log.Fatalf("entity is nil! (%#v)", id)
	}
	return e
}

func (em *EntityManager) Remove(id EntityID) bool {
	if _, ok := em.storage[id]; !ok {
		log.Printf("attempted to remove an non-existing entity! (%d)", id)
		return false
	}
	em.storage[id].id = EntityUnknown
	delete(em.storage, id)
	return true
}

func (em EntityManager) Count() int {
	return len(em.storage)
}

func (em *EntityManager) Update(uc *UpdateContext) {
	for _, e := range em.storage {
		// TODO FIXME default behavior flag check?
		// TODO add the go keyword for environments that isnt single-threaded
		uc.physics.UpdateEntity(e, uc)
		em.SpecialBehavior(e, uc)
	}
}

func (em EntityManager) DrawEntity(e *Entity, dc *DrawContext) {
	sprite, ok := em.spriteFuncs[e.kind]
	if !ok {
		log.Fatalf("entity kind %i doesn't have a sprite func!", e.kind)
	}
	describe := sprite(e, dc)
	dc.draw.DrawImage(describe.source, describe.posX*em.coordScale, describe.posY*em.coordScale)
}

func (em *EntityManager) Draw(dc *DrawContext) {
	// TODO: render entities into a texture like what tile manager does
	// TODO: good enough for now
	visibleRegion := dc.draw.VisibleRegion()

	for _, entity := range em.storage {
		/*
			sprite_width, sprite_height := float64(entity.spritesheet.sprite_width), float64(entity.spritesheet.sprite_height)
			if entity.x+sprite_width < visible_region.x0 || entity.x > visible_region.x1 || entity.y+sprite_height < visible_region.y0 || entity.y > visible_region.y1 {
				continue
			}
		*/
		if entity.ShouldDraw(&visibleRegion) {
			em.DrawEntity(entity, dc)
		}

	}
}
