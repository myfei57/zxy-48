package tank

type CapacityPlan struct {
	Reserve float64
}

func NewCapacityPlan(reserve float64) *CapacityPlan {
	return &CapacityPlan{Reserve: reserve}
}

func (p *CapacityPlan) Usable(capacity float64) float64 {
	usable := capacity - p.Reserve
	if usable < 0 {
		return 0
	}
	return usable
}
