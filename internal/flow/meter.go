package flow

import "github.com/google/uuid"

type Meter struct {
	ID   string
	Name string
	Unit string
	Zero float64
}

func NewMeter(name string, unit string) *Meter {
	return &Meter{
		ID:   uuid.NewString(),
		Name: name,
		Unit: unit,
	}
}

func (m *Meter) SetZero(zero float64) {
	m.Zero = zero
}
