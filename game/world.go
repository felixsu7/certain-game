package game

import (
	"github.com/felixsu7/certain-game/core"
)

const (
	offsetX = 57265
	offsetY = 824654
	period  = 0.75
	freq    = 1.0 / period
)

func (ms *MainScene) initTiles(g *core.Game) {
	ms.registerTileHelper(g, 0, "light_grass", core.TileData{})
	ms.registerTileHelper(g, 1, "medium_grass", core.TileData{})
	ms.registerTileHelper(g, 2, "dark_grass", core.TileData{})
	ms.registerTileHelper(g, 3, "sand", core.TileData{
		Friction: 12.5,
	})
	ms.registerTileHelper(g, 4, "snow", core.TileData{
		Friction: 15.0,
	})
	ms.registerTileHelper(g, 5, "solid_rock", core.TileData{
		Solid: true,
	})
	ms.registerTileHelper(g, 6, "magma_block", core.TileData{
		Solid: true,
	})
	ms.registerTileHelper(g, 7, "ice", core.TileData{
		Friction: 1.0,
	})

	// TODO FIXME Not all tiles are being painted
	ms.worldGenPriority = []core.TileID{6, 5, 3, 0, 2, 0, 1, 4, 7}
}

func (ms *MainScene) registerTileHelper(
	g *core.Game,
	id core.TileID,
	name string,
	data core.TileData,
) {
	ms.registeredTiles[core.TileIDSetMain+id] = name
	g.Sprite.RegisterTileSprite(
		core.TileIDSetMain+core.TileID(id<<core.TileIDTileShift), //nolint:gosec
		SpritesheetTiles,
		int(id),
		0,
	)

	g.World.Tiles.TileData[core.TileIDSetMain+id] = data
}

func (ms *MainScene) generateWorld(g *core.Game) {
	r := 10
	for y := -r; y < r; y++ {
		for x := -r; x < r; x++ {
			chunk := core.NewChunk()
			for i := range chunk.Tiles {
				chunk.SetLocalTile(
					i%16,
					i/16,
					ms.sampleTile((i%16)+(x*16), (i/16)+(y*16), &g.Random),
				)
			}
			//
			g.World.Tiles.SetChunk(
				uint(x+core.WorldCenterChunk),
				uint(y+core.WorldCenterChunk),
				&chunk,
			)
		}
	}
}

func (ms *MainScene) sampleTile(x, y int, rm *core.RandomManager) core.TileID {
	value := rm.Noise2D(float64(x+offsetX)*freq, float64(y+offsetY)*freq)

	clampedValue := core.ClampInt(
		int(value*float64(len(ms.worldGenPriority))),
		0,
		len(ms.worldGenPriority)-1,
	)

	return core.TileIDSetMain + (ms.worldGenPriority[clampedValue] << core.TileIDTileShift) //nolint:gosec
}
