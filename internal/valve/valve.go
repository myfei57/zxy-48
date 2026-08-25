package valve

import (
	"time"

	"github.com/google/uuid"
)

type State string

const (
	StateClosed State = "closed"
	StateOpen   State = "open"
)

type Valve struct {
	ID        string
	Name      string
	State     State
	ChangedAt time.Time
}

func NewValve(name string) *Valve {
	return &Valve{
		ID:    uuid.NewString(),
		Name:  name,
		State: StateClosed,
	}
}

func (v *Valve) Open(now time.Time) {
	v.State = StateOpen
	v.ChangedAt = now
}

func (v *Valve) Close(now time.Time) {
	v.State = StateClosed
	v.ChangedAt = now
}

func (v *Valve) IsOpen() bool {
	return v.State == StateOpen
}
