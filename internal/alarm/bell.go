package alarm

import "time"

type NurseBell struct {
	Rings []string
}

func NewNurseBell() *NurseBell {
	return &NurseBell{
		Rings: []string{},
	}
}

func (b *NurseBell) Ring(source string, at time.Time) {
	b.Rings = append(b.Rings, source)
}
