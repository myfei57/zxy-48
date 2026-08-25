package ward

type UsageLedger struct {
	byWard map[string]float64
}

func NewUsageLedger() *UsageLedger {
	return &UsageLedger{
		byWard: map[string]float64{},
	}
}

func (l *UsageLedger) Add(wardID string, volume float64) {
	l.byWard[wardID] += volume
}

func (l *UsageLedger) Total(wardID string) float64 {
	return l.byWard[wardID]
}

func (l *UsageLedger) All() map[string]float64 {
	return l.byWard
}
