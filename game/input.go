package game

import (
	"github.com/felixsu7/certain-game/core"
	"github.com/hajimehoshi/ebiten/v2"
)

func (ms *MainScene) bindPressingKeys(g *core.Game) {
	g.Input.BindPressingKey(core.ControlButtonD, func(*core.Game) {
		player := g.World.Entities.Storage[ms.playerID]

		for _, entity := range g.World.Entities.Storage {
			force := player.Pos.Sub(entity.Pos).Normalize()

			entity.Push(force.X*5, force.Y*5)
		}
	})

	g.Input.BindPressingKey(core.ControlButtonX, func(*core.Game) {
		player := g.World.Entities.Storage[ms.playerID]

		kind := EntityKindNPC + (core.EntityKind(core.DefaultPRNG.IntRanged(1, 4) << core.EntityKindMinorShift)) //nolint:gosec
		for range 10 {
			npc := HelperMakeNPCEntity(
				kind,
				core.Vector2D{
					X: player.Pos.X + float64(core.DefaultPRNG.IntRanged(-5, 5)),
					Y: player.Pos.Y + float64(core.DefaultPRNG.IntRanged(-5, 5)),
				},
			)
			g.World.Entities.Add(&npc)
		}
	})

	g.Input.BindPressingKey(core.ControlDirectionLeft, func(*core.Game) {
		player := g.World.Entities.Storage[ms.playerID]

		player.Walk(core.GeneralDirectionLeft)
	})
	g.Input.BindPressingKey(core.ControlDirectionRight, func(*core.Game) {
		player := g.World.Entities.Storage[ms.playerID]

		player.Walk(core.GeneralDirectionRight)
	})
	g.Input.BindPressingKey(core.ControlDirectionDown, func(*core.Game) {
		player := g.World.Entities.Storage[ms.playerID]

		player.Walk(core.GeneralDirectionDown)
	})
	g.Input.BindPressingKey(core.ControlDirectionUp, func(*core.Game) {
		player := g.World.Entities.Storage[ms.playerID]

		player.Walk(core.GeneralDirectionUp)
	})
	g.Input.BindPressingKey(core.ControlNothing, func(*core.Game) {
		player := g.World.Entities.Storage[ms.playerID]

		player.State.Walking = 0
	})
}

func (ms *MainScene) bindJustPressedKeys(g *core.Game) {
	g.Input.BindJustPressedKey(core.ControlButtonB, func(*core.Game) {
		ms.tilePaintSelector--
		ms.tilePaintSelector = core.TileID( //nolint:gosec
			core.ClampInt(
				int(ms.tilePaintSelector),
				int(core.TileIDSetMain),
				int(core.TileIDSetMain)+len(ms.registeredTiles),
			),
		)
	})
	g.Input.BindJustPressedKey(core.ControlButtonC, func(*core.Game) {
		ms.tilePaintSelector++
		ms.tilePaintSelector = core.TileID( //nolint:gosec
			core.ClampInt(
				int(ms.tilePaintSelector),
				int(core.TileIDSetMain),
				int(core.TileIDSetMain)+len(ms.registeredTiles),
			),
		)
	})

	g.Input.BindJustPressedKey(core.ControlButtonZ, func(*core.Game) {
		if ms.cameraLock {
			ms.cameraLock = false
		} else {
			ms.cameraLock = true
		}
	})

	g.Input.BindJustPressedKey(core.ControlButtonE, func(*core.Game) {
		g.Graphics.ZoomIn()
	})

	g.Input.BindJustPressedKey(core.ControlButtonF, func(*core.Game) {
		g.Graphics.ZoomOut()
	})

	g.Input.BindJustPressedKey(core.ControlButtonA, func(*core.Game) {
		for _, entity := range g.World.Entities.Storage {
			forceX := (g.Random.Float() - 0.5) * 2
			forceY := (g.Random.Float() - 0.5) * 2

			entity.Push(forceX*20, forceY*20)
		}
	})

	g.Input.BindJustPressedKey(core.ControlButtonY, func(*core.Game) {
		if ebiten.IsFullscreen() {
			ebiten.SetFullscreen(false)
		} else {
			ebiten.SetFullscreen(true)
		}
	})
}
