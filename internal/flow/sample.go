package flow

import (
	"time"

	"medgas/internal/store"
)

type Sample struct {
	MeterID  string
	Window   string
	Raw      float64
	Adjusted float64
	At       time.Time
}

type SampleCollector struct {
	Store   *store.ZeroStore
	Meter   *Meter
	Samples []Sample
}

func NewSampleCollector(store *store.ZeroStore, meter *Meter) *SampleCollector {
	return &SampleCollector{
		Store:   store,
		Meter:   meter,
		Samples: []Sample{},
	}
}

func (s *SampleCollector) AddSample(raw float64, window string, at time.Time) Sample {
	zero := s.Store.Load(s.Meter.ID, window)
	adjusted := raw - zero
	if adjusted < 0 {
		adjusted = 0
	}
	sample := Sample{
		MeterID:  s.Meter.ID,
		Window:   window,
		Raw:      raw,
		Adjusted: adjusted,
		At:       at,
	}
	s.Samples = append(s.Samples, sample)
	return sample
}
