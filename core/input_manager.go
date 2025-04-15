package core

import (
	"log"
	"runtime"
	"strings"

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

type Cursor struct {
	Pos     IntPosition
	IsTouch bool
	Since   Timestamp
	TouchID ebiten.TouchID
}

type InputManager struct {
	keyBuffer              map[int]int
	Keymappings            map[ebiten.Key]int
	PressingKeyBindings    map[int][]func(*Game)
	JustPressedKeyBindings map[int][]func(*Game)
	pressedKeys            []ebiten.Key
	UsingTouch             bool
	UsingMouse             bool
	Cursors                []Cursor
}

func NewInputManager() InputManager {
	im := InputManager{
		keyBuffer:              make(map[int]int),
		Keymappings:            make(map[ebiten.Key]int),
		PressingKeyBindings:    make(map[int][]func(*Game)),
		JustPressedKeyBindings: make(map[int][]func(*Game)),
		pressedKeys:            make([]ebiten.Key, 0),
		Cursors:                make([]Cursor, 0, 1),
	}

	// FIXME Use better detection of platforms using touch or mouse.
	if strings.HasPrefix(runtime.GOOS, "android") || strings.HasPrefix(runtime.GOOS, "ios") ||
		strings.HasPrefix(runtime.GOOS, "js") {
		im.UsingTouch = true
	}
	if strings.HasPrefix(runtime.GOOS, "windows") || strings.HasPrefix(runtime.GOOS, "linux") ||
		strings.HasPrefix(runtime.GOOS, "darwin") ||
		strings.HasPrefix(runtime.GOOS, "js") {
		im.UsingMouse = true
	}

	return im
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
	newCursors := make([]Cursor, 0, 1)
	if im.UsingMouse {
		mouseX, mouseY := ebiten.CursorPosition()
		newCursors = append(newCursors, Cursor{
			Pos:     IntPosition{mouseX, mouseY},
			IsTouch: false,
			Since:   PresentTimestamp(),
		})
	}
	if im.UsingTouch {
		for _, touchID := range ebiten.AppendTouchIDs([]ebiten.TouchID{}) {
			touchX, touchY := ebiten.TouchPosition(touchID)
			newCursors = append(newCursors, Cursor{
				Pos:     IntPosition{touchX, touchY},
				IsTouch: true,
				TouchID: touchID,
			})
		}
	}

	im.Cursors = newCursors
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

func (im *InputManager) MainCursor() (Cursor, bool) {
	log.Println(im.Cursors)
	if len(im.Cursors) == 0 {
		return Cursor{}, false
	}
	return im.Cursors[0], true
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
