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

func (t Timestamp) FromPresent(secs float64) Timestamp {
	return (t + Timestamp(secs*1000))
}

type TimeManager struct {
	firstUpdate  Timestamp
	lastUpdate   Timestamp
	framesPassed int
}

func NewTimeManager() TimeManager {
	firstUpdate := PresentTimestamp()

	return TimeManager{
		firstUpdate: firstUpdate,
		lastUpdate:  firstUpdate,
	}
}

func (tm *TimeManager) FromPresent(secs float64) Timestamp {
	return (tm.lastUpdate + Timestamp(secs*1000))
}

func (tm *TimeManager) Update() float64 {
	present := PresentTimestamp()
	delta := float64(present-tm.lastUpdate) / 1000
	tm.lastUpdate = present
	tm.framesPassed++

	return delta
}
