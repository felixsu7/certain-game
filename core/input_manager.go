package core

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	ControlUnmapped       = -1
	ControlNothing        = 0
	ControlAnything       = 1
	ControlShift          = 2
	ControlDebug          = 9
	ControlDirectionLeft  = 11
	ControlDirectionRight = 12
	ControlDirectionDown  = 13
	ControlDirectionUp    = 14
	ControlButtonX        = 21
	ControlButtonY        = 22
	ControlButtonZ        = 23
	ControlButtonA        = 24
	ControlButtonB        = 25
	ControlButtonC        = 26
	ControlButtonD        = 27
	ControlButtonE        = 28
	ControlButtonF        = 29
)

type InputManager struct {
	keyBuffer   map[int]int
	keymappings map[ebiten.Key]int
}

func NewInputManager() InputManager {
	return InputManager{
		keyBuffer:   make(map[int]int),
		keymappings: make(map[ebiten.Key]int),
	}
}

func (im *InputManager) SetKeymap(key ebiten.Key, control int) {
	im.keymappings[key] = control
}

func (im *InputManager) SetupDefaultKeymappings() {
	im.SetKeymap(ebiten.KeyShift, ControlShift)
	im.SetKeymap(ebiten.Key0, ControlDebug)
	im.SetKeymap(ebiten.KeyA, ControlDirectionLeft)
	im.SetKeymap(ebiten.KeyD, ControlDirectionRight)
	im.SetKeymap(ebiten.KeyS, ControlDirectionDown)
	im.SetKeymap(ebiten.KeyW, ControlDirectionUp)
	im.SetKeymap(ebiten.KeyX, ControlButtonX)
	im.SetKeymap(ebiten.KeyY, ControlButtonY)
	im.SetKeymap(ebiten.KeyZ, ControlButtonZ)
	im.SetKeymap(ebiten.KeyI, ControlButtonA)
	im.SetKeymap(ebiten.KeyO, ControlButtonB)
	im.SetKeymap(ebiten.KeyP, ControlButtonC)
	im.SetKeymap(ebiten.KeyJ, ControlButtonD)
	im.SetKeymap(ebiten.KeyK, ControlButtonE)
	im.SetKeymap(ebiten.KeyL, ControlButtonF)
}

func (im *InputManager) Update() {
	pressedKeys := make([]ebiten.Key, 0)
	pressedKeys = inpututil.AppendPressedKeys(pressedKeys)
	newKeyBuffer := make(map[int]int)
	for _, key := range pressedKeys {
		control, exists := im.keymappings[key]
		if exists {
			newKeyBuffer[control] = im.keyBuffer[control] + 1
		}
	}
	im.keyBuffer = newKeyBuffer
}

func (im InputManager) Controlling(control int) bool {
	switch control {
	case ControlNothing:
		return len(im.keyBuffer) == 0
	case ControlAnything:
		return len(im.keyBuffer) != 0
	}
	return im.keyBuffer[control] != 0
}

func (im *InputManager) JustControlled(control int) bool {
	return im.keyBuffer[control] == 1
}
