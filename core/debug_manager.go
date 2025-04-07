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
	logs:            make([]Log, 0, 1000),
	SeverityFilter:  InfoSeverity,
	enableLogging:   true,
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
	Data     []any
}

type DebugManager struct {
	EnabledGizmos   map[string]bool
	Gizmos          map[string]Gizmo
	GloballyEnabled bool

	ExposedVariables         map[string]string
	disabledExposedVariables map[string]bool

	logs           []Log
	SeverityFilter Severity
	enableLogging  bool
}

func NewDebugManager() DebugManager {
	return DebugManager{
		EnabledGizmos:            make(map[string]bool),
		Gizmos:                   make(map[string]Gizmo),
		GloballyEnabled:          false,
		logs:                     make([]Log, 0, 1000),
		SeverityFilter:           InfoSeverity,
		ExposedVariables:         make(map[string]string),
		disabledExposedVariables: make(map[string]bool),
		enableLogging:            true,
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
	dm.ExposedVariables[name] = fmt.Sprint(data...)
}

func (dm *DebugManager) ExposeFormatted(name string, format string, data ...any) {
	dm.ExposedVariables[name] = fmt.Sprintf(format, data...)
}

func (dm *DebugManager) ClearExposedVariables() {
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

func InterpretLogData(data ...any) (area string, message string) {
	if len(data) == 0 {
		return "Unspecified", "Unspecified"
	}
	if len(data) == 1 {
		return "Unspecified", fmt.Sprint(data[0])
	}
	if len(data) == 2 {
		return fmt.Sprint(data[0]), fmt.Sprint(data[1])
	}
	return fmt.Sprint(data[0]), fmt.Sprintf(fmt.Sprint(data[1]), data[2:]...)
}

func (dm *DebugManager) FlushLogs() {
	if dm.GloballyEnabled {
		for _, log := range dm.logs {
			area, message := InterpretLogData(log.Data...)
			line := fmt.Sprintf(LogFormatString, SeverityStrings[log.Severity], time.UnixMilli(int64(log.Time)).Format(ISO8601), area, message)
			println(line)
		}
	}
	dm.logs = make([]Log, 0, 1000)
}

func (dm *DebugManager) Log(severity Severity, data ...any) {
	if !dm.enableLogging {
		return
	}
	if dm.SeverityFilter > severity {
		return
	}

	log := Log{
		Severity: severity,
		Time:     PresentTimestamp(),
		Data:     data,
	}

	dm.logs = append(dm.logs, log)

	if len(dm.logs) > 1000 {
		dm.FlushLogs()
		dm.Warn("Forced Log FLush.")
	}
}

func (dm *DebugManager) Trace(data ...any) {
	dm.Log(TraceSeverity, data...)
}

func (dm *DebugManager) Info(data ...any) {
	dm.Log(InfoSeverity, data...)
}

func (dm *DebugManager) Warn(data ...any) {
	dm.Log(WarnSeverity, data...)
}

func (dm *DebugManager) Error(data ...any) {
	dm.Log(ErrorSeverity, data...)
}

func (dm *DebugManager) Fatal(data ...any) {
	dm.Log(FatalSeverity, data...)
}
