package core

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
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

func (i *InputManager) IsPressingAnything() bool {
	return len(i.keyBuffer) != 0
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

func (i *InputManager) IsPressed(key ebiten.Key) bool {
	return i.keyBuffer[key] != 0
}

func (i *InputManager) IsJustPressed(key ebiten.Key) bool {
	return i.keyBuffer[key] == 1
}
