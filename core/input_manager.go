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
	keyBuffer              map[int]int
	Keymappings            map[ebiten.Key]int
	PressingKeyBindings    map[int][]func(*Game)
	JustPressedKeyBindings map[int][]func(*Game)
	pressedKeys            []ebiten.Key
}

func NewInputManager() InputManager {
	return InputManager{
		keyBuffer:              make(map[int]int),
		Keymappings:            make(map[ebiten.Key]int),
		PressingKeyBindings:    make(map[int][]func(*Game)),
		JustPressedKeyBindings: make(map[int][]func(*Game)),

		pressedKeys: make([]ebiten.Key, 0),
	}
}

func (im *InputManager) SetKeymap(key ebiten.Key, control int) {
	im.Keymappings[key] = control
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

// FIXME hacky fix to capture pressed keys that wasnt detected in InputManager.Update
// Still doesn't work that well though.
func (im *InputManager) Capture() {
	im.pressedKeys = inpututil.AppendPressedKeys(im.pressedKeys)
}

func (im *InputManager) Update(g *Game) {
	newKeyBuffer := make(map[int]int)

	for _, key := range im.pressedKeys {
		control, exists := im.Keymappings[key]
		if exists {
			newKeyBuffer[control] = im.keyBuffer[control] + 1
		}
	}

	im.keyBuffer = newKeyBuffer
	im.pressedKeys = make([]ebiten.Key, 0)
	im.executeBindings(g)
}

func (im *InputManager) executeBindings(g *Game) {
	for control, amount := range im.keyBuffer {
		// If it was pressed for more than one frame, it is not just pressed anymore.
		if amount != 1 {
			continue
		}

		for _, binding := range im.JustPressedKeyBindings[control] {
			binding(g)
		}
	}

	for control := range im.keyBuffer {
		for _, binding := range im.PressingKeyBindings[control] {
			binding(g)
		}
	}

	if len(im.keyBuffer) == 0 {
		for _, binding := range im.PressingKeyBindings[ControlNothing] {
			binding(g)
		}
	}

	if len(im.keyBuffer) != 0 {
		for _, binding := range im.PressingKeyBindings[ControlAnything] {
			binding(g)
		}
	}
}

func (im *InputManager) BindPressingKey(control int, binding func(*Game)) {
	if im.PressingKeyBindings[control] == nil {
		im.PressingKeyBindings[control] = []func(*Game){}
	}

	im.PressingKeyBindings[control] = append(im.PressingKeyBindings[control], binding)
}

func (im *InputManager) BindJustPressedKey(control int, binding func(*Game)) {
	if im.JustPressedKeyBindings[control] == nil {
		im.JustPressedKeyBindings[control] = []func(*Game){}
	}

	im.JustPressedKeyBindings[control] = append(im.JustPressedKeyBindings[control], binding)
}

func (im *InputManager) ClearPressingKeyBindings() {
	im.PressingKeyBindings = make(map[int][]func(*Game))
}

func (im *InputManager) ClearJustPressedKeyBindings() {
	im.JustPressedKeyBindings = make(map[int][]func(*Game))
}

func (im *InputManager) Controlling(control int) bool {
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
