package core

import "time"

type TimeManager struct {
	firstUpdate  time.Time
	lastUpdate   time.Time
	framesPassed int
}

func NewTimeManager() TimeManager {
	return TimeManager{
		firstUpdate: time.Now(),
	}
}

func (t *TimeManager) Update() float64 {
	dt := time.Since(t.lastUpdate).Seconds()
	t.lastUpdate = time.Now()
	t.framesPassed++
	return dt
}
