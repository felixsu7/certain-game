package core

import (
	"log"
)

type BehaviorFunc func(*Entity, *Game)
type SpriteFunc func(*Entity, *Game) *EntityDrawDescriber
type BoundingBoxFunc func(*Entity, *Game) Box

type EntityManager struct {
	Storage          map[EntityID]*Entity
	counter          uint64
	behaviorFuncs    map[EntityKind]BehaviorFunc
	spriteFuncs      map[EntityKind]SpriteFunc
	boundingBoxFuncs map[EntityKind]BoundingBoxFunc
}

func NewEntityManager() EntityManager {
	return EntityManager{
		Storage: make(map[EntityID]*Entity),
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

func (em *EntityManager) AABB(e *Entity, uc *Game) Box {
	kind := (e.Kind & EntityKindMajorMask) >> EntityKindMajorShift
	aabb, ok := em.boundingBoxFuncs[kind]
	if !ok {
		log.Printf("entity kind %X doesn't have an AABB func!", kind)
		return Box{}
	}
	return aabb(e, uc)
}

func (em *EntityManager) SpecialBehavior(e *Entity, uc *Game) {
	kind := (e.Kind & EntityKindMajorMask) >> EntityKindMajorShift
	if behavior, exists := em.behaviorFuncs[kind]; exists {
		behavior(e, uc)
	}
}

func (em *EntityManager) Add(e *Entity) EntityID {
	if _, exists := em.Storage[EntityID(em.counter)]; exists {
		log.Fatal("this should not happen!")
	}
	e.Id = EntityID(em.counter)
	em.Storage[EntityID(em.counter)] = e
	em.counter++
	return EntityID(em.counter - 1)
}

func (em *EntityManager) Set(e *Entity, id EntityID) {
	if _, ok := em.Storage[id]; ok {
		log.Fatalf("attempted to set id %X into an existing entity! (%#v)", id, e)
	}
	e.Id = id
	em.Storage[id] = e
}

func (em *EntityManager) Get(id EntityID) *Entity {
	e, ok := em.Storage[id]
	if !ok {
		log.Fatalf("entity is nil! (%#v)", id)
	}
	return e
}

func (em *EntityManager) Remove(id EntityID) bool {
	if _, ok := em.Storage[id]; !ok {
		log.Printf("attempted to remove an non-existing entity! (%X)", id)
		return false
	}
	em.Storage[id].Id = EntityUnknown
	delete(em.Storage, id)
	return true
}

func (em EntityManager) Count() int {
	return len(em.Storage)
}

func (em *EntityManager) Update(uc *Game) {
	for _, e := range em.Storage {
		// TODO FIXME default behavior flag check?
		// TODO add the go keyword for environments that isnt single-threaded
		uc.World.Physics.UpdateEntity(e, uc)
		em.SpecialBehavior(e, uc)
	}
}

func (em EntityManager) DrawEntity(e *Entity, dc *Game) {
	kind := (e.Kind & EntityKindMajorMask) >> EntityKindMajorShift
	sprite, ok := em.spriteFuncs[kind]
	if !ok {
		log.Fatalf("entity major kind (%X from %X)  doesn't have a sprite func!", kind, e.Kind)
	}
	describe := sprite(e, dc)
	// TODO FIXME uhhhhhhh
	dc.Graphics.Draw(dc.screen, describe.Source, describe.PosX*TileSize, describe.PosY*TileSize)
}

func (em *EntityManager) Draw(dc *Game) {
	// TODO: render entities into a texture like what tile manager does
	// TODO: good enough for now
	visibleRegion := dc.Graphics.VisibleRegion()

	for _, entity := range em.Storage {
		if entity.ShouldDraw(&visibleRegion) {
			em.DrawEntity(entity, dc)
		}

	}
}
