package valve

type SealMonitor struct {
	Flaps  int
	Alerts []string
}

func NewSealMonitor() *SealMonitor {
	return &SealMonitor{
		Flaps:  0,
		Alerts: []string{},
	}
}

func (s *SealMonitor) RecordSwitch(count int) {
	if count >= 4 {
		s.Flaps++
		s.Alerts = append(s.Alerts, "manifold flapping loosens seals")
	}
}
