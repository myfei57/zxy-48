package pressure

import "time"

type Monitor struct {
	Sensor        *Sensor
	PressureAlarm *PressureAlarm
	Threshold     float64
}

func NewMonitor(sensor *Sensor, pressureAlarm *PressureAlarm, threshold float64) *Monitor {
	return &Monitor{
		Sensor:        sensor,
		PressureAlarm: pressureAlarm,
		Threshold:     threshold,
	}
}

func (m *Monitor) Observe(reading float64, now time.Time) bool {
	m.Sensor.Record(reading)
	if reading > m.Threshold {
		return m.PressureAlarm.OnAbnormal(reading, now)
	}
	return false
}
