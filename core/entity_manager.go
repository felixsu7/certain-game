package core

import (
	"log"
)

type EntityManager struct {
	storage          map[EntityID]*Entity
	counter          uint64
	coordScale       float64
	behaviorFuncs    map[EntityKind]BehaviorFunc
	spriteFuncs      map[EntityKind]SpriteFunc
	boundingBoxFuncs map[EntityKind]BoundingBoxFunc
}

func NewEntityManager() EntityManager {
	return EntityManager{
		storage: make(map[EntityID]*Entity),
		//		coordScale:    1.0,
		behaviorFuncs:    make(map[EntityKind]BehaviorFunc),
		spriteFuncs:      make(map[EntityKind]SpriteFunc),
		boundingBoxFuncs: make(map[EntityKind]BoundingBoxFunc),
		counter:          1,
	}
}

func (em *EntityManager) SetEntityKindFuncs(kind EntityKind, bf BehaviorFunc, sf SpriteFunc, bbf BoundingBoxFunc) {
	kind = (kind & EntityKindMajorMask) >> EntityKindMajorShift
	em.behaviorFuncs[kind] = bf
	em.spriteFuncs[kind] = sf
	em.boundingBoxFuncs[kind] = bbf
}

func (em *EntityManager) AABB(e *Entity, uc *UpdatingContext) Box {
	kind := (e.kind & EntityKindMajorMask) >> EntityKindMajorShift
	aabb, ok := em.boundingBoxFuncs[kind]
	if !ok {
		log.Printf("entity kind %X doesn't have an AABB func!", kind)
		return Box{}
	}
	return aabb(e, uc)
}

func (em *EntityManager) SpecialBehavior(e *Entity, uc *UpdatingContext) {
	kind := (e.kind & EntityKindMajorMask) >> EntityKindMajorShift
	if behavior, exists := em.behaviorFuncs[kind]; exists {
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
		log.Fatalf("attempted to set id %X into an existing entity! (%#v)", id, e)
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
		log.Printf("attempted to remove an non-existing entity! (%X)", id)
		return false
	}
	em.storage[id].id = EntityUnknown
	delete(em.storage, id)
	return true
}

func (em EntityManager) Count() int {
	return len(em.storage)
}

func (em *EntityManager) Update(uc *UpdatingContext) {
	for _, e := range em.storage {
		// TODO FIXME default behavior flag check?
		// TODO add the go keyword for environments that isnt single-threaded
		uc.physics.UpdateEntity(e, uc)
		em.SpecialBehavior(e, uc)
	}
}

func (em EntityManager) DrawEntity(e *Entity, dc *DrawingContext) {
	kind := (e.kind & EntityKindMajorMask) >> EntityKindMajorShift
	sprite, ok := em.spriteFuncs[kind]
	if !ok {
		log.Fatalf("entity major kind (%X from %X)  doesn't have a sprite func!", kind, e.kind)
	}
	describe := sprite(e, dc)
	dc.draw.Draw(describe.source, describe.posX*em.coordScale, describe.posY*em.coordScale)
}

func (em *EntityManager) Draw(dc *DrawingContext) {
	// TODO: render entities into a texture like what tile manager does
	// TODO: good enough for now
	visibleRegion := dc.draw.VisibleRegion()

	for _, entity := range em.storage {
		if entity.ShouldDraw(&visibleRegion) {
			em.DrawEntity(entity, dc)
		}

	}
}
