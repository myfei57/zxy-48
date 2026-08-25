package ward

type WardOccupancy struct {
	Occupied int
	Beds     int
}

type Occupancy struct {
	byWard map[string]WardOccupancy
}

func NewOccupancy() *Occupancy {
	return &Occupancy{byWard: map[string]WardOccupancy{}}
}

func (o *Occupancy) Update(wardID string, occupied int, beds int) {
	o.byWard[wardID] = WardOccupancy{Occupied: occupied, Beds: beds}
}

func (o *Occupancy) Rate(wardID string) float64 {
	entry, ok := o.byWard[wardID]
	if !ok || entry.Beds <= 0 {
		return 0
	}
	return float64(entry.Occupied) / float64(entry.Beds)
}

func (o *Occupancy) All() map[string]WardOccupancy {
	return o.byWard
}
