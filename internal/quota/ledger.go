package quota

import "time"

type UsageEntry struct {
	WardID string
	Week   string
	Volume float64
	At     time.Time
}

type Ledger struct {
	entries []UsageEntry
}

func NewLedger() *Ledger {
	return &Ledger{
		entries: []UsageEntry{},
	}
}

func (l *Ledger) Add(entry UsageEntry) {
	l.entries = append(l.entries, entry)
}

func (l *Ledger) WeekTotal(wardID string, week string) float64 {
	total := 0.0
	for _, entry := range l.entries {
		if entry.WardID == wardID && entry.Week == week {
			total += entry.Volume
		}
	}
	return total
}

func (l *Ledger) All() []UsageEntry {
	return l.entries
}
