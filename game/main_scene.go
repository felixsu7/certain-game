package game

import (
	"fmt"

	"github.com/felixsu7/certain-game/core"
	"github.com/hajimehoshi/ebiten/v2"
)

type MainScene struct {
	cameraLock        bool
	playerID          core.EntityID
	tilePaintSelector core.TileID
	registeredTiles   map[core.TileID]string
	worldGenPriority  []core.TileID
}

func (ms *MainScene) Init(g *core.Game) error {
	ms.registeredTiles = make(map[core.TileID]string)
	ms.worldGenPriority = make([]core.TileID, 0)

	ms.initResources(g)
	ms.initTiles(g)
	ms.initEntities(g)
	ms.initGizmos(g)
	ms.generateWorld(g)

	g.Input.SetupDefaultKeymappings()
	ms.bindJustPressedKeys(g)
	ms.bindPressingKeys(g)

	ms.cameraLock = true

	ms.playerID = core.EntityDefaultPlayer
	ms.tilePaintSelector = core.TileIDSetMain

	g.Debug.GloballyEnabled = true

	return nil
}

func (ms *MainScene) Load(g *core.Game) error {
	return nil
}

func (ms *MainScene) Unload(g *core.Game) error {
	return nil
}

func (ms *MainScene) Update(g *core.Game, dt float64) {
	player := g.World.Entities.Storage[ms.playerID]

	if ms.cameraLock {
		g.Graphics.PositionCamera(player.Pos.X+0.5, player.Pos.Y+0.5)
	}

	ms.exposeVariables(g)
	g.World.Update(g)
}

func (ms *MainScene) Draw(g *core.Game, screen *ebiten.Image) {
	g.World.Draw(g)
}

func (ms *MainScene) exposeVariables(g *core.Game) {
	player := g.World.Entities.Storage[ms.playerID]
	standingOnTile, _ := core.EntityCurrentTile(
		&g.World.Tiles,
		g.World.Entities.BoundingBox(player, g),
	)
	x, y := uint(player.Pos.X), uint(player.Pos.Y)
	l, c := core.LocalAndChunkPos(x, y)

	g.Debug.Expose("FPS", fmt.Sprintf("%.01f", ebiten.ActualFPS()))
	g.Debug.Expose("TPS", fmt.Sprintf("%.01f", ebiten.ActualTPS()))
	g.Debug.Expose("Player Coordinates", fmt.Sprintf("%.01f, %.01f", player.Pos.X, player.Pos.Y))
	g.Debug.Expose("Chunk Coordinates", fmt.Sprintf("%d, %d", c.X, c.Y))
	g.Debug.Expose("Chunk Local Coordinates", fmt.Sprintf("%d, %d", l%16, l/16))
	g.Debug.Expose(
		"Standing on Tile",
		ms.registeredTiles[standingOnTile],
	)
	g.Debug.Expose("Player Velocity", player.Vel)
	g.Debug.Expose("Entity Count", len(g.World.Entities.Storage))
	g.Debug.Expose("Selected Tile", ms.registeredTiles[ms.tilePaintSelector])
}
