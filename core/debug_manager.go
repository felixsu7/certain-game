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
	EnabledGizmos   Set[string]
	Gizmos          map[string]Gizmo
	GloballyEnabled bool

	ExposedVariables        map[string]string
	enabledExposedVariables Set[string]

	logs           []Log
	SeverityFilter Severity
	enableLogging  bool
}

func NewDebugManager() DebugManager {
	return DebugManager{
		EnabledGizmos:           make(Set[string]),
		Gizmos:                  make(map[string]Gizmo),
		GloballyEnabled:         false,
		logs:                    make([]Log, 0, 1000),
		SeverityFilter:          InfoSeverity,
		ExposedVariables:        make(map[string]string),
		enabledExposedVariables: make(Set[string]),
		enableLogging:           true,
	}
}

func (dm *DebugManager) AddGizmo(name string, gizmo Gizmo) {
	dm.Gizmos[name] = gizmo
}

func (dm *DebugManager) AddDefaultGizmos() {
	dm.AddGizmo("basicExposedVariablesHUD", func(g *Game, i *ebiten.Image) {
		if i == nil {
			return
		}

		strings := []string{}

		for name, data := range dm.ExposedVariables {
			if dm.enabledExposedVariables.Contains(name) {
				strings = append(strings, fmt.Sprintf("%s: %s", name, data))
			}
		}

		sort.Strings(strings)

		for idx, string := range strings {
			ebitenutil.DebugPrintAt(i, string, 0, idx*16)
		}
	})
}

func (dm *DebugManager) Expose(name string, data ...any) {
	dm.ExposedVariables[name] = fmt.Sprint(data...)
	dm.enabledExposedVariables.Add(name)
}

func (dm *DebugManager) ExposeFormatted(name string, format string, data ...any) {
	dm.ExposedVariables[name] = fmt.Sprintf(format, data...)
}

func (dm *DebugManager) ClearExposedVariables() {
	dm.ExposedVariables = make(map[string]string)
}

func (dm *DebugManager) Update(g *Game, dt float64) {
	if !dm.GloballyEnabled {
		return
	}

	for gizmo := range dm.EnabledGizmos {
		if dm.EnabledGizmos.Contains(gizmo) {
			dm.Gizmos[gizmo](g, nil)
		}
	}
}

func (dm *DebugManager) Draw(g *Game, screen *ebiten.Image) {
	if !dm.GloballyEnabled {
		return
	}

	for gizmo := range dm.EnabledGizmos {
		if dm.EnabledGizmos.Contains(gizmo) {
			dm.Gizmos[gizmo](g, screen)
		}
	}
}

func InterpretLogData(data ...any) (string, string) {
	if len(data) == 0 {
		return "Unspecified Area", "Unspecified Message"
	}

	if len(data) == 1 {
		return "Unspecified Area", fmt.Sprint(data[0])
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
			line := fmt.Sprintf(
				LogFormatString,
				SeverityStrings[log.Severity],
				time.UnixMilli(int64(log.Time)).Format(ISO8601),
				area,
				message,
			)
			// For now, this is fine.
			println(line) //nolint:forbidigo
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
