package core

import (
	"fmt"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

var Logger = &DebugManager{
	GloballyEnabled: true,
	logs:            make([]Log, 0, 1024),
	SeverityFilter:  InfoSeverity,
}

var SeverityStrings = []string{"TRACE", "INFO", "WARN", "ERROR", "FATAL"}

const (
	ISO8601         = "2006-01-02T15:04:05" // TODO FIXME: include millis
	LogFormatString = "[%s] {%s} (%s): %s"
)

const (
	TraceSeverity Severity = 0
	InfoSeverity  Severity = 1
	WarnSeverity  Severity = 2
	ErrorSeverity Severity = 3
	FatalSeverity Severity = 4
)

type Severity uint8

type Gizmo func(*Game, *ebiten.Image)

type Log struct {
	Severity Severity
	Time     Timestamp
	Area     string
	Message  string
}

type DebugManager struct {
	EnabledGizmos   map[string]bool
	Gizmos          map[string]Gizmo
	GloballyEnabled bool

	ExposedVariables         map[string]string
	disabledExposedVariables map[string]bool

	logs           []Log
	logsCounter    int
	SeverityFilter Severity
}

func NewDebugManager() DebugManager {
	return DebugManager{
		EnabledGizmos:            make(map[string]bool),
		Gizmos:                   make(map[string]Gizmo),
		GloballyEnabled:          false,
		logs:                     make([]Log, 0, 1024),
		SeverityFilter:           InfoSeverity,
		ExposedVariables:         make(map[string]string),
		disabledExposedVariables: make(map[string]bool),
	}
}

func (dm *DebugManager) AddGizmo(name string, gizmo Gizmo) {
	dm.Gizmos[name] = gizmo
	dm.EnabledGizmos[name] = false
}

func (dm *DebugManager) AddDefaultGizmos() {
	dm.AddGizmo("basicExposedVariablesHUD", func(g *Game, i *ebiten.Image) {
		if i == nil {
			return
		}
		strings := []string{}
		for name, data := range dm.ExposedVariables {
			if dm.disabledExposedVariables[name] {
				continue
			}
			strings = append(strings, fmt.Sprintf("%s: %s", name, data))
		}

		sort.Strings(strings)

		for idx, string := range strings {
			ebitenutil.DebugPrintAt(i, string, 0, idx*16)
		}
	})
}

func (dm *DebugManager) ToggleGizmo(name string, state bool) {
	dm.EnabledGizmos[name] = state
}

func (dm *DebugManager) Expose(name string, data ...any) {
	dm.ExposedVariables[name] = fmt.Sprint(data)
}

func (dm *DebugManager) ClearExposedData() {
	dm.ExposedVariables = make(map[string]string)
}

func (dm *DebugManager) ToggleExposure(name string, state bool) {
	dm.disabledExposedVariables[name] = !state
}

func (dm *DebugManager) Update(g *Game, dt float64) {
	if !dm.GloballyEnabled {
		return
	}
	for gizmo, enabled := range dm.EnabledGizmos {
		if enabled {
			dm.Gizmos[gizmo](g, nil)
		}
	}
}

func (dm *DebugManager) Draw(g *Game, screen *ebiten.Image) {
	if !dm.GloballyEnabled {
		return
	}
	for gizmo, enabled := range dm.EnabledGizmos {
		if enabled {
			dm.Gizmos[gizmo](g, screen)
		}
	}
}

func (dm *DebugManager) FlushLogs() {
	if dm.GloballyEnabled {
		for _, log := range dm.logs {
			message := fmt.Sprintf(LogFormatString, SeverityStrings[log.Severity], time.UnixMilli(int64(log.Time)).Format(ISO8601), log.Area, log.Message)
			println(message)
		}
	}
	dm.logs = make([]Log, 0, 1024)
	dm.logsCounter = 0
}

func (dm *DebugManager) Trace(area, message string, data ...any) {
	if dm.SeverityFilter > TraceSeverity {
		return
	}
	dm.logsCounter++
	dm.logs = append(dm.logs, Log{TraceSeverity, PresentTimestamp(), area, fmt.Sprintf(message, data)})
}

func (dm *DebugManager) Info(area, message string, data ...any) {
	if dm.SeverityFilter > InfoSeverity {
		return
	}
	dm.logsCounter++
	dm.logs = append(dm.logs, Log{InfoSeverity, PresentTimestamp(), area, fmt.Sprintf(message, data)})
}

func (dm *DebugManager) Warn(area, message string, data ...any) {
	if dm.SeverityFilter > WarnSeverity {
		return
	}
	dm.logsCounter++
	dm.logs = append(dm.logs, Log{WarnSeverity, PresentTimestamp(), area, fmt.Sprintf(message, data)})
}

func (dm *DebugManager) Error(area, message string, data ...any) {
	if dm.SeverityFilter > ErrorSeverity {
		return
	}
	dm.logsCounter++
	dm.logs = append(dm.logs, Log{ErrorSeverity, PresentTimestamp(), area, fmt.Sprintf(message, data)})
}

func (dm *DebugManager) Fatal(area, message string, data ...any) {
	if dm.SeverityFilter > FatalSeverity {
		return
	}
	dm.logsCounter++
	dm.logs = append(dm.logs, Log{FatalSeverity, PresentTimestamp(), area, fmt.Sprintf(message, data)})
}
