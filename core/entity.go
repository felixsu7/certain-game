package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type EntityKind int
type EntityID uint64

const (
	EntityStateless EntityKind = 0
	EntityPlayer    EntityKind = 1
	EntityNPC       EntityKind = 2
)

type Entity interface {
	ID() EntityID
	Kind() EntityKind
	SetID(EntityID)
}

type BaseEntity struct {
	id   EntityID
	kind EntityKind
}

func (e BaseEntity) ID() EntityID {
	return e.id
}

func (e BaseEntity) Kind() EntityKind {
	return e.kind
}

func (e *BaseEntity) SetID(id EntityID) {
	e.id = id
}

type ComponentWalking struct {
	currentlyWalking bool
	direction        GeneralDirection // TODO move this somewhere
	walkingSince     Timestamp
}

func (p *AbilityPhysics) Walk(direction GeneralDirection, w *ComponentWalking) {
	if !w.currentlyWalking {
		w.currentlyWalking = true
		w.walkingSince = PresentTimestamp()
	}
	switch direction {
	case DirectionLeft:
		p.Push(-p.speed, 0)
	case DirectionRight:
		p.Push(p.speed, 0)
	case DirectionDown:
		p.Push(0, p.speed)
	case DirectionUp:
		p.Push(0, -p.speed)
	}

	w.direction = direction
}

type PlayerEntity struct {
	BaseEntity
	Position
	Sprite
	ComponentWalking
	AbilityPhysics
}

// TODO FIXME
func (e *PlayerEntity) Update(state *StateManager, dt float64) int {
	// TODO make the speed limit and friction vary on different kinds of entities

	e.velocityX = ClampFloat(e.velocityX, -DefaultSpeedLimit, DefaultSpeedLimit)
	e.velocityY = ClampFloat(e.velocityY, -DefaultSpeedLimit, DefaultSpeedLimit)

	e.posX += e.velocityX * dt
	e.posY += e.velocityY * dt

	e.velocityX = DecayToZero(e.velocityX, e.friction*dt)
	e.velocityY = DecayToZero(e.velocityY, e.friction*dt)

	return 0
}

func (e *PlayerEntity) Draw(dm *DrawManager, sm *SpriteManager) int {
	// TODO dont use TileSize
	dm.DrawImage(sm.Get(int(e.spritesheetID)).DefaultHumanSprite(&e.ComponentWalking), e.posX*TileSize, e.posY*TileSize)
	return 0
}

type NPCEntity struct {
	BaseEntity
	Position
	Sprite
	ComponentWalking
	AbilityPhysics
	currentlyMoving bool
	swapStateIn     Timestamp
}

func (e *NPCEntity) Update(state *StateManager, dt float64) int {
	if e.swapStateIn < PresentTimestamp() {
		if e.currentlyMoving {
			e.currentlyMoving = false
			e.swapStateIn.FromPresent(10)
		} else {
			e.currentlyMoving = true
			e.swapStateIn.FromPresent(5)
		}
	}
	if e.currentlyMoving {
		e.Walk(e.direction, &e.ComponentWalking)
	}
	e.velocityX = ClampFloat(e.velocityX, -DefaultSpeedLimit, DefaultSpeedLimit)
	e.velocityY = ClampFloat(e.velocityY, -DefaultSpeedLimit, DefaultSpeedLimit)

	e.posX += e.velocityX * dt
	e.posY += e.velocityY * dt

	e.velocityX = DecayToZero(e.velocityX, e.friction*dt)
	e.velocityY = DecayToZero(e.velocityY, e.friction*dt)

	return 0
}

func (e *NPCEntity) Draw(dm *DrawManager, sm *SpriteManager) int {
	// TODO dont use TileSize
	dm.DrawImage(sm.Get(int(e.spritesheetID)).DefaultHumanSprite(&e.ComponentWalking), e.posX*TileSize, e.posY*TileSize)
	return 0
}

func (s Spritesheet) DefaultHumanSprite(w *ComponentWalking) *ebiten.Image {
	variant := (int(PresentTimestamp()-w.walkingSince) / 250) % 2

	if variant == 1 {
		variant = 2
	} 

	if !w.currentlyWalking {
		variant = 1
	}
	dir := 0

	switch w.direction {
	case DirectionLeft:
		dir = 1
	case DirectionRight:
		dir = 2
	case DirectionDown:
		dir = 0
	case DirectionUp:
		dir = 3
	}

	return s.SpriteXY(variant, dir)
}
