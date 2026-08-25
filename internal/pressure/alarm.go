package pressure

import (
	"fmt"
	"time"

	"medgas/internal/alarm"
)

type PressureAlarm struct {
	Suppression *alarm.Suppression
	Center      *alarm.Center
	Sensor      *Sensor
	Threshold   float64
}

func NewPressureAlarm(suppression *alarm.Suppression, center *alarm.Center, sensor *Sensor, threshold float64) *PressureAlarm {
	return &PressureAlarm{
		Suppression: suppression,
		Center:      center,
		Sensor:      sensor,
		Threshold:   threshold,
	}
}

func (p *PressureAlarm) OnAbnormal(reading float64, now time.Time) bool {
	if reading <= p.Threshold {
		return false
	}
	_, active := p.Center.ActiveFor(p.Sensor.ID)
	if active && p.Suppression.IsSuppressed(p.Sensor.ID, now) {
		return false
	}
	p.Center.Raise(
		p.Sensor.ID,
		fmt.Sprintf("pressure %.3f exceeds threshold %.3f", reading, p.Threshold),
		alarm.SeverityCritical,
		now,
	)
	return true
}
