package tank

import (
	"time"

	"github.com/google/uuid"

	"medgas/internal/store"
)

type Tank struct {
	ID          string
	Name        string
	Service     string
	Capacity    float64
	Level       float64
	Temperature float64
	UpdatedAt   time.Time
}

func NewTank(name string, service string, capacity float64) *Tank {
	return &Tank{
		ID:       uuid.NewString(),
		Name:     name,
		Service:  service,
		Capacity: capacity,
	}
}

func (t *Tank) SetLevel(level float64, temperature float64, now time.Time) {
	t.Level = level
	t.Temperature = temperature
	t.UpdatedAt = now
}

func (t *Tank) ToSnapshot() store.TankSnapshot {
	return store.TankSnapshot{
		ID:          t.ID,
		Name:        t.Name,
		Service:     t.Service,
		Capacity:    t.Capacity,
		Level:       t.Level,
		Temperature: t.Temperature,
		UpdatedAt:   t.UpdatedAt,
	}
}

func FromSnapshot(snapshot store.TankSnapshot) *Tank {
	return &Tank{
		ID:          snapshot.ID,
		Name:        snapshot.Name,
		Service:     snapshot.Service,
		Capacity:    snapshot.Capacity,
		Level:       snapshot.Level,
		Temperature: snapshot.Temperature,
		UpdatedAt:   snapshot.UpdatedAt,
	}
}
