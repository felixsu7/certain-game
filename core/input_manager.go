package core

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	Unmapped      = -1
	Nothing       = 0
	Anything      = 1
	Shift         = 2
	MainButton    = 3
	AltMainButton = 4
	Debug         = 9

	LeftDirection  = 11
	RightDirection = 12
	DownDirection  = 13
	UpDirection    = 14

	ButtonX = 21
	ButtonY = 22
	ButtonZ = 23
	ButtonA = 24
	ButtonB = 25
	ButtonC = 26
	ButtonD = 27
	ButtonE = 28
	ButtonF = 29

	ZoomIn  = 31
	ZoomOut = 32
)

type KeyBuffer map[ebiten.Key]int

type InputManager struct {
	keyBuffer KeyBuffer
	// TODO make keymapping here
	keymappings map[ebiten.Key]int
}

func NewInputManager() InputManager {
	return InputManager{
		keyBuffer:   make(map[ebiten.Key]int),
		keymappings: make(map[ebiten.Key]int),
	}
}

func (im *InputManager) Update() {
	pressedKeys := make([]ebiten.Key, 0)
	pressedKeys = inpututil.AppendPressedKeys(pressedKeys)
	newKeyBuffer := make(map[ebiten.Key]int)
	for _, key := range pressedKeys {
		newKeyBuffer[ebiten.Key(key)] = im.keyBuffer[ebiten.Key(key)] + 1
	}
	im.keyBuffer = newKeyBuffer
}

func (im InputManager) Map(control int) int {
	// TODO: make it mobile friendly and keymapping
	switch control {
	case Shift:
		return im.keyBuffer[ebiten.KeyShift]
	case Debug:
		return im.keyBuffer[ebiten.KeyG]
	case MainButton:
		return im.keyBuffer[ebiten.KeyEnter]
	case AltMainButton:
		return im.keyBuffer[ebiten.KeySpace]
	case LeftDirection:
		return im.keyBuffer[ebiten.KeyA]
	case RightDirection:
		return im.keyBuffer[ebiten.KeyD]
	case DownDirection:
		return im.keyBuffer[ebiten.KeyS]
	case UpDirection:
		return im.keyBuffer[ebiten.KeyW]
	case ButtonX:
		return im.keyBuffer[ebiten.KeyQ]
	case ButtonY:
		return im.keyBuffer[ebiten.KeyE]
	case ButtonZ:
		return im.keyBuffer[ebiten.KeyR]
	case ButtonA:
		return im.keyBuffer[ebiten.KeyI]
	case ButtonB:
		return im.keyBuffer[ebiten.KeyO]
	case ButtonC:
		return im.keyBuffer[ebiten.KeyP]
	case ButtonD:
		return im.keyBuffer[ebiten.KeyZ]
	case ButtonE:
		return im.keyBuffer[ebiten.KeyX]
	case ButtonF:
		return im.keyBuffer[ebiten.KeyC]
	case ZoomIn:
		return Unmapped
	case ZoomOut:
		return Unmapped
	}
	return Unmapped
}

func (im InputManager) Controlling(control int) bool {
	switch control {
	case Nothing:
		return len(im.keyBuffer) == 0
	case Anything:
		return len(im.keyBuffer) != 0
	}
	return im.Map(control) != 0
}

func (im *InputManager) JustControlled(control int) bool {
	return im.Map(control) == 1
}
