package quota

type Quota struct {
	WardID     string
	WeekKey    string
	Limit      float64
	Used       float64
	Configured float64
}

func NewQuota(wardID string, limit float64, weekKey string) *Quota {
	return &Quota{
		WardID:     wardID,
		WeekKey:    weekKey,
		Limit:      limit,
		Configured: limit,
	}
}

func (q *Quota) Remaining() float64 {
	remaining := q.Limit - q.Used
	if remaining < 0 {
		return 0
	}
	return remaining
}

func (q *Quota) CanAllocate(volume float64) bool {
	return q.Used+volume <= q.Limit
}
