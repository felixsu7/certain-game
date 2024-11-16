package core

import (
	"time"
)

type Timestamp int64

func PresentTimestamp() Timestamp {
	return Timestamp(time.Now().UnixMilli())
}

func (t Timestamp) TimeStruct() time.Time {
	return time.UnixMilli(int64(t))
}

func (t Timestamp) FromPresent(secs float64) {
	t += Timestamp(secs * 1000)
}

type TimeManager struct {
	firstUpdate  time.Time
	lastUpdate   time.Time
	framesPassed int
	delta        float64
}

func NewTimeManager() TimeManager {
	firstUpdate := time.Now()
	return TimeManager{
		firstUpdate: firstUpdate,
		lastUpdate:  firstUpdate,
	}
}

func (tm TimeManager) Delta() float64 {
	return tm.delta
}

func (tm *TimeManager) Update() float64 {
	tm.delta = time.Since(tm.lastUpdate).Seconds()
	tm.lastUpdate = time.Now()
	tm.framesPassed++
	return tm.delta
}
