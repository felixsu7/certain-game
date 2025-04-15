package game

import "github.com/felixsu7/certain-game/core"

func generateWorld(g *core.Game) {
	for y := 20; y > -20; y-- {
		for x := -20; x < 20; x++ {
			chunk := core.NewChunk()
			for i := range chunk.Tiles {
				chunk.SetLocalTile(
					i%16,
					i/16,
					sampleTile((i%16)+(x*16), (i/16)-(y*16), &g.Random),
				)
			}

			g.World.Tiles.SetChunk(x, y, &chunk)
		}
	}
}

func sampleTile(x, y int, rm *core.RandomManager) core.TileID {
	value := rm.Noise2D(float64(x+offsetX)*freq, float64(y+offsetY)*freq)

	clampedValue := core.ClampInt(int(value*registeredTiles), 0, registeredTiles)

	return core.TileIDSetMain + (core.TileID(clampedValue) << core.TileIDTileShift) //nolint:gosec
}
