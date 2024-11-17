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
	v := ((gm.perlin.Noise2D(float64(x)*0.030, float64(y)*0.030) + 1) / 2) * 8
	return TileID(v)
}

func (gm *GenerationManager) GenerateTiles(tm *TileManager) {
	for i := range tm.storage {
		tileX, tileY := tm.To2DIndex(i)
		tm.Set(gm.RandomTile(tileX, tileY), tileX, tileY)
	}
}

func (gm *GenerationManager) GenerateEntities(em *EntityManager) {
	player1 := em.helperMakePlayer(EntityKindPlayerRed, 1)
	em.Add(&player1)

	player2 := em.helperMakePlayer(EntityKindPlayerPink, 2)
	em.Add(&player2)

	player3 := em.helperMakePlayer(EntityKindPlayerBlue, 3)
	em.Add(&player3)

	player4 := em.helperMakePlayer(EntityKindPlayerCyan, 4)
	em.Add(&player4)

	em.SetEntityKindFuncs(EntityKindPlayerRed, DefaultPlayerBehaviorFunc, DefaultPlayerSpriteFunc)
	em.SetEntityKindFuncs(EntityKindPlayerPink, DefaultPlayerBehaviorFunc, DefaultPlayerSpriteFunc)
	em.SetEntityKindFuncs(EntityKindPlayerBlue, DefaultPlayerBehaviorFunc, DefaultPlayerSpriteFunc)
	em.SetEntityKindFuncs(EntityKindPlayerCyan, DefaultPlayerBehaviorFunc, DefaultPlayerSpriteFunc)
	em.SetEntityKindFuncs(EntityKindNPCRed, BasicNPCBehavior, DefaultNPCSpriteFunc)
	em.SetEntityKindFuncs(EntityKindNPCPink, BasicNPCBehavior, DefaultNPCSpriteFunc)
	em.SetEntityKindFuncs(EntityKindNPCBlue, BasicNPCBehavior, DefaultNPCSpriteFunc)
	em.SetEntityKindFuncs(EntityKindNPCCyan, BasicNPCBehavior, DefaultNPCSpriteFunc)
}

// TODO FIXME not here
func helperMakeNPCEntity(kind EntityKind, posX, posY float64) Entity {
	return Entity{
		posX:  posX,
		posY:  posY,
		kind:  kind,
		state: EntityState{},
		speed: float64(DefaultPRNG.IntRanged(0, 20)) / 10,
	}
}

// TODO FIXME not here
func (em *EntityManager) helperMakePlayer(kind EntityKind, speed float64) Entity {
	return Entity{
		posX:  float64(em.counter),
		posY:  float64(em.counter),
		kind:  kind,
		state: EntityState{},
		speed: speed,
	}
}
