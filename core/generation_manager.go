package core

type GenerationManager struct {
	perlin Perlin
}

func NewGenerationManager(seed int) GenerationManager {
	return GenerationManager{
		perlin: *NewPerlin(2, 2, 8, int64(seed)),
	}
}

func (gm *GenerationManager) RandomTile(x, y int) TileID {
	v := ((gm.perlin.Noise2D(float64(x)/10, float64(y)/10) + 1) / 2) * 8
	return TileID(v)
}

func (gm *GenerationManager) GenerateTiles(tm *TileManager) {
	for i := range tm.storage {
		tileX, tileY := tm.To2DIndex(i)
		tm.Set(gm.RandomTile(tileX, tileY), tileX, tileY)
	}
}

func (gm *GenerationManager) GenerateEntities(em *EntityManager) {
	player1 := em.helperMakePlayer(1)
	em.Add(&player1)

	player2 := em.helperMakePlayer(2)
	em.Add(&player2)

	player3 := em.helperMakePlayer(3)
	em.Add(&player3)

	player4 := em.helperMakePlayer(4)
	em.Add(&player4)

	em.SetBehaviorFunc(EntityKindPlayer, func(e *Entity, dt float64, sm *StateManager) {
		if e.state.walking != 0 {
			e.state.walking += 1.25 * e.speed
		}
	})
	em.SetBehaviorFunc(EntityKindNPC, BasicNPCBehavior)

	em.SetSpriteFunc(EntityKindPlayer, DefaultPlayerSpriteFunc)
	em.SetSpriteFunc(EntityKindNPC, DefaultNPCSpriteFunc)
}

// TODO FIXME not here
func helperMakeNPCEntity(posX, posY float64) Entity {
	return Entity{
		posX:  posX,
		posY:  posY,
		kind:  EntityKindNPC,
		state: EntityState{},
		speed: float64(DefaultPRNG.IntRanged(0, 20)) / 10,
	}
}

// TODO FIXME not here
func (em *EntityManager) helperMakePlayer(speed float64) Entity {
	return Entity{
		posX:  float64(em.counter),
		posY:  float64(em.counter),
		kind:  EntityKindPlayer,
		state: EntityState{},
		speed: speed,
	}
}
