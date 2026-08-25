package alarm

import (
	"time"

	"github.com/google/uuid"
)

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

type Alarm struct {
	ID       string
	Source   string
	Message  string
	Severity Severity
	RaisedAt time.Time
	Active   bool
	Level    int
}

type Center struct {
	Bell     *NurseBell
	Notifier *Notifier
	alarms   map[string]*Alarm
	order    []string
}

func NewCenter(bell *NurseBell, notifier *Notifier) *Center {
	return &Center{
		Bell:     bell,
		Notifier: notifier,
		alarms:   map[string]*Alarm{},
		order:    []string{},
	}
}

func (c *Center) Raise(source string, message string, severity Severity, at time.Time) *Alarm {
	item := &Alarm{
		ID:       uuid.NewString(),
		Source:   source,
		Message:  message,
		Severity: severity,
		RaisedAt: at,
		Active:   true,
		Level:    1,
	}
	c.alarms[item.ID] = item
	c.order = append(c.order, item.ID)
	if c.Bell != nil {
		c.Bell.Ring(source, at)
	}
	if c.Notifier != nil && c.Notifier.OnAlarm != nil {
		c.Notifier.OnAlarm(item)
	}
	return item
}

func (c *Center) Acknowledge(id string) bool {
	item, ok := c.alarms[id]
	if !ok {
		return false
	}
	item.Active = false
	return true
}

func (c *Center) ActiveFor(source string) (*Alarm, bool) {
	for _, item := range c.alarms {
		if item.Source == source && item.Active {
			return item, true
		}
	}
	return nil, false
}

func (c *Center) ActiveAlarms() []*Alarm {
	out := make([]*Alarm, 0, len(c.alarms))
	for _, id := range c.order {
		if item := c.alarms[id]; item.Active {
			out = append(out, item)
		}
	}
	return out
}

func (c *Center) Get(id string) (*Alarm, bool) {
	item, ok := c.alarms[id]
	return item, ok
}
