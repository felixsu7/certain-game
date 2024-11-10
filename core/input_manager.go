package core

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	UNMAPPED      = -1
	NOTHING       = 0
	ANYTHING      = 1
	SHIFT         = 2
	MAIN_BUTTON_X = 3
	MAIN_BUTTON_Y = 4
	DEBUG         = 9

	DIRECTION_LEFT  = 11
	DIRECTION_RIGHT = 12
	DIRECTION_DOWN  = 13
	DIRECTION_UP    = 14

	BUTTON_X = 21
	BUTTON_Y = 22
	BUTTON_Z = 23
	BUTTON_A = 24
	BUTTON_B = 25
	BUTTON_C = 26
	BUTTON_D = 27
	BUTTON_E = 28
	BUTTON_F = 29

	ZOOM_IN  = 31
	ZOOM_OUT = 32
)

type KeyBuffer map[ebiten.Key]int

type InputManager struct {
	keyBuffer KeyBuffer
	// TODO make keymapping here
	keymap map[int]int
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
	// TODO: make it mobile friendly and keymapping
	switch control {
	case SHIFT:
		return i.keyBuffer[ebiten.KeyShift]
	case DEBUG:
		return i.keyBuffer[ebiten.KeyG]
	case MAIN_BUTTON_X:
		return i.keyBuffer[ebiten.KeyEnter]
	case MAIN_BUTTON_Y:
		return i.keyBuffer[ebiten.KeySpace]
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
	case BUTTON_A:
		return i.keyBuffer[ebiten.KeyI]
	case BUTTON_B:
		return i.keyBuffer[ebiten.KeyO]
	case BUTTON_C:
		return i.keyBuffer[ebiten.KeyP]
	case BUTTON_D:
		return i.keyBuffer[ebiten.KeyZ]
	case BUTTON_E:
		return i.keyBuffer[ebiten.KeyX]
	case BUTTON_F:
		return i.keyBuffer[ebiten.KeyC]
	case ZOOM_IN:
		return UNMAPPED
	case ZOOM_OUT:
		return UNMAPPED
	}
	return UNMAPPED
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
	return i.Map(control) == 1
}
