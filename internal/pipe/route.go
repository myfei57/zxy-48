package pipe

import (
	"time"

	"medgas/internal/ward"
)

type UsageBook struct {
	SectionID string
	WardID    string
	Volume    float64
	At        time.Time
}

type Route struct {
	Registry *SectionRegistry
	Ledger   *ward.UsageLedger
	Books    []UsageBook
}

func NewRoute(registry *SectionRegistry, ledger *ward.UsageLedger) *Route {
	return &Route{
		Registry: registry,
		Ledger:   ledger,
		Books:    []UsageBook{},
	}
}

func (r *Route) BookUsage(sectionID string, volume float64, at time.Time) UsageBook {
	wardID := r.Registry.Mapping.WardForSection(sectionID)
	r.Ledger.Add(wardID, volume)
	book := UsageBook{
		SectionID: sectionID,
		WardID:    wardID,
		Volume:    volume,
		At:        at,
	}
	r.Books = append(r.Books, book)
	return book
}

func (r *Route) TotalForWard(wardID string) float64 {
	return r.Ledger.Total(wardID)
}
