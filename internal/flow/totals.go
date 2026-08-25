package flow

type TotalsEngine struct {
	Collector *SampleCollector
}

func NewTotalsEngine(collector *SampleCollector) *TotalsEngine {
	return &TotalsEngine{
		Collector: collector,
	}
}

func (t *TotalsEngine) TotalForWindow(window string) float64 {
	total := 0.0
	for _, sample := range t.Collector.Samples {
		if sample.Window == window {
			total += sample.Adjusted
		}
	}
	return total
}
