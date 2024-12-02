package core

type GenerationManager struct {
	noise NoiseManager
}

func NewGenerationManager(seed int) GenerationManager {
	noise := NewNoiseManager(seed)
	return GenerationManager{
		noise: noise,
	}
}

func (gm *GenerationManager) RandomTile(x, y int) TileID {
	v := TileID(((gm.noise.Noise2D(float64(x)*0.030, float64(y)*0.030) + 1) / 2) * 7)
	return TileIDSetMain + (v << TileIDTileShift)
}

func (gm *GenerationManager) GenerateTiles(tm *TileManager) {
	tm.tileData[TileIDSetMain+5] = TileData{
		solid: true,
	}
	tm.tileData[TileIDSetMain+4] = TileData{
		friction: 0.5,
	}

	for y := 5; y > -5; y-- {
		for x := -5; x < 5; x++ {
			chunk := NewChunk(x, y)
			for i := range chunk.tiles {
				chunk.Set(i%16, i/16, gm.RandomTile((i%16)+(x*16), (i/16)-(y*16)))
			}

			tm.ChunkSet(x, y, &chunk)
		}
	}
}

func (gm *GenerationManager) GenerateEntities(em *EntityManager) {
	player1 := em.helperMakePlayer(EntityKindPlayerRed, 1)
	em.Add(&player1)
	/*
		player2 := em.helperMakePlayer(EntityKindPlayerPink, 2)
		em.Add(&player2)

		player3 := em.helperMakePlayer(EntityKindPlayerBlue, 3)
		em.Add(&player3)

		player4 := em.helperMakePlayer(EntityKindPlayerCyan, 4)
		em.Add(&player4)
	*/
	em.SetEntityKindFuncs(EntityKindPlayer, DefaultPlayerBehaviorFunc, DefaultPlayerSpriteFunc, HumanBoundingBoxFunc)
	em.SetEntityKindFuncs(EntityKindNPC, BasicNPCBehavior, DefaultNPCSpriteFunc, HumanBoundingBoxFunc)
}

// TODO FIXME not here
func helperMakeNPCEntity(kind EntityKind, pos Vector2D) Entity {
	return Entity{
		pos:   pos,
		kind:  kind,
		state: EntityState{},
		speed: float64(DefaultPRNG.IntRanged(0, 20)) / 10,
	}
}

// TODO FIXME not here
func (em *EntityManager) helperMakePlayer(kind EntityKind, speed float64) Entity {
	return Entity{
		pos: Vector2D{

			x: 0, //float64(em.counter),
			y: 0, //float64(em.counter),
		},
		kind:  kind,
		state: EntityState{},
		speed: speed,
	}
}
