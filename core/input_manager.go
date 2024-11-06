package core

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	NOTHING  = 0
	ANYTHING = 1

	DIRECTION_LEFT  = 11
	DIRECTION_RIGHT = 12
	DIRECTION_DOWN  = 13
	DIRECTION_UP    = 14

	BUTTON_X = 21
	BUTTON_Y = 22
	BUTTON_Z = 23
)

type KeyBuffer map[ebiten.Key]int

type InputManager struct {
	keyBuffer KeyBuffer
}

func NewInputManager() InputManager {
	return InputManager{
		keyBuffer: make(map[ebiten.Key]int),
	}
}

func (i *InputManager) Update() {
	pressedKeys := make([]ebiten.Key, 0)
	pressedKeys = inpututil.AppendPressedKeys(pressedKeys)
	newKeyBuffer := make(map[ebiten.Key]int)
	for _, key := range pressedKeys {
		newKeyBuffer[ebiten.Key(key)] = i.keyBuffer[ebiten.Key(key)] + 1
	}
	i.keyBuffer = newKeyBuffer
}

func (i InputManager) Map(control int) int {
	// TODO: make it mobile friendly
	switch control {
	case DIRECTION_LEFT:
		return i.keyBuffer[ebiten.KeyA]
	case DIRECTION_RIGHT:
		return i.keyBuffer[ebiten.KeyD]
	case DIRECTION_DOWN:
		return i.keyBuffer[ebiten.KeyS]
	case DIRECTION_UP:
		return i.keyBuffer[ebiten.KeyW]
	case BUTTON_X:
		return i.keyBuffer[ebiten.KeyQ]
	case BUTTON_Y:
		return i.keyBuffer[ebiten.KeyE]
	case BUTTON_Z:
		return i.keyBuffer[ebiten.KeyR]
	}
	return -1 // TODO
}

func (i InputManager) Controlling(control int) bool {
	switch control {
	case NOTHING:
		return len(i.keyBuffer) == 0
	case ANYTHING:
		return len(i.keyBuffer) != 0
	}
	return i.Map(control) != 0
}

func (i *InputManager) JustControlled(control int) bool {
	// TODO: make it buffered, it is unreliable atm
	return i.Map(control) == 1
}
