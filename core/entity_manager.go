package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type (
	BehaviorFunc    func(*Entity, *Game)
	SpriteFunc      func(*Entity, *Game) *EntityDrawDescriber
	BoundingBoxFunc func(*Entity, *Game) AABB
)

type EntityManager struct {
	Storage          map[EntityID]*Entity
	counter          uint64
	behaviorFuncs    map[EntityKind]BehaviorFunc
	spriteFuncs      map[EntityKind]SpriteFunc
	boundingBoxFuncs map[EntityKind]BoundingBoxFunc
}

func NewEntityManager() EntityManager {
	return EntityManager{
		Storage:          make(map[EntityID]*Entity),
		behaviorFuncs:    make(map[EntityKind]BehaviorFunc),
		spriteFuncs:      make(map[EntityKind]SpriteFunc),
		boundingBoxFuncs: make(map[EntityKind]BoundingBoxFunc),
		counter:          1,
	}
}

func (em *EntityManager) SetEntityKindFuncs(
	kind EntityKind,
	bf BehaviorFunc,
	sf SpriteFunc,
	bbf BoundingBoxFunc,
) {
	kind = (kind & EntityKindMajorMask) >> EntityKindMajorShift
	em.behaviorFuncs[kind] = bf
	em.spriteFuncs[kind] = sf
	em.boundingBoxFuncs[kind] = bbf
}

func (em *EntityManager) BoundingBox(e *Entity, g *Game) AABB {
	kind := (e.Kind & EntityKindMajorMask) >> EntityKindMajorShift
	aabb, ok := em.boundingBoxFuncs[kind]

	if !ok {
		Logger.Info("EntityManager", "entity kind %X doesn't have an AABB func!", kind)

		return AABB{}
	}

	return aabb(e, g)
}

func (em *EntityManager) Behavior(e *Entity, g *Game) {
	kind := (e.Kind & EntityKindMajorMask) >> EntityKindMajorShift
	if behavior, exists := em.behaviorFuncs[kind]; exists {
		behavior(e, g)
	}
}

func (em *EntityManager) Add(e *Entity) EntityID {
	if _, exists := em.Storage[EntityID(em.counter)]; exists {
		Logger.Fatal("EntityManager", "this should not happen!")
	}

	e.Id = EntityID(em.counter)
	em.Storage[EntityID(em.counter)] = e
	em.counter++

	return EntityID(em.counter - 1)
}

func (em *EntityManager) Set(e *Entity, id EntityID) {
	if _, ok := em.Storage[id]; ok {
		Logger.Fatal(
			"EntityManager",
			"attempted to set id %X into an existing entity! (%#v)",
			id,
			e,
		)
	}

	e.Id = id
	em.Storage[id] = e
}

/*
func (em *EntityManager) Get(id EntityID) *Entity {
	e, ok := em.Storage[id]
	if !ok {
		log.Fatalf("entity is nil! (%#v)", id)
	}
	return e
}
*/

func (em *EntityManager) Remove(id EntityID) bool {
	if _, ok := em.Storage[id]; !ok {
		Logger.Warn("EntityManager", "attempted to remove an non-existing entity! (%X)", id)

		return false
	}

	em.Storage[id].Id = EntityUnknown
	delete(em.Storage, id)

	return true
}

func (em *EntityManager) Update(g *Game) {
	for _, e := range em.Storage {
		// TODO FIXME default behavior flag check?
		// TODO add the go keyword for environments that isnt single-threaded
		go g.World.Physics.UpdateEntity(e, g)
		go em.Behavior(e, g)
	}
}

func (em *EntityManager) DrawEntity(e *Entity, g *Game) {
	kind := (e.Kind & EntityKindMajorMask) >> EntityKindMajorShift
	sprite, ok := em.spriteFuncs[kind]

	if !ok {
		Logger.Warn(
			"EntityManager",
			"entity major kind (%X from %X) doesn't have a sprite func!",
			kind,
			e.Kind,
		)

		return
	}

	describe := sprite(e, g)
	// TODO FIXME uhhhhhhh
	g.Graphics.Draw(g.Screen, describe.Source, describe.PosX*TileSize, describe.PosY*TileSize)
}

func (em *EntityManager) Draw(g *Game) {
	// TODO: render entities into a texture like what tile manager does
	// TODO: good enough for now
	visibleRegion := g.Graphics.VisibleRegion()

	for _, entity := range em.Storage {
		if entity.ShouldDraw(&visibleRegion) {
			em.DrawEntity(entity, g)
		}
	}
}

// EntityDrawDescriber Describes how an entity should be drawn, might turned into a generic struct.
type EntityDrawDescriber struct {
	Source *ebiten.Image
	PosX   float64
	PosY   float64
}
