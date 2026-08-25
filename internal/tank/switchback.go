package tank

type SwitchBackPolicy struct {
	LowThreshold   float64
	Margin         float64
	StableReadings int
	readings       []float64
}

func NewSwitchBackPolicy(lowThreshold float64, margin float64, stableReadings int) *SwitchBackPolicy {
	return &SwitchBackPolicy{
		LowThreshold:   lowThreshold,
		Margin:         margin,
		StableReadings: stableReadings,
		readings:       []float64{},
	}
}

func (p *SwitchBackPolicy) Record(level float64) {
	p.readings = append(p.readings, level)
	if len(p.readings) > p.StableReadings {
		p.readings = p.readings[len(p.readings)-p.StableReadings:]
	}
}

func (p *SwitchBackPolicy) ShouldSwitchBack() bool {
	if len(p.readings) < p.StableReadings {
		return false
	}
	target := p.LowThreshold + p.Margin
	for _, level := range p.readings {
		if level < target {
			return false
		}
	}
	return true
}
