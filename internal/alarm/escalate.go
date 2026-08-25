package alarm

import "time"

type Escalator struct {
	Center  *Center
	Windows []Window
}

func NewEscalator(center *Center, windows []Window) *Escalator {
	return &Escalator{
		Center:  center,
		Windows: windows,
	}
}

func (e *Escalator) Escalate(item *Alarm, at time.Time) int {
	level := 1
	for _, window := range e.Windows {
		if at.Sub(item.RaisedAt) >= window.Deadline {
			level = window.Level
		}
	}
	item.Level = level
	return level
}
