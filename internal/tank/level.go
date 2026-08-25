package tank

type ManifoldSource interface {
	ActiveManifold() string
	RateFor(manifoldID string) float64
}

type MassConverter interface {
	ToMass(level float64, temperature float64) float64
}

type LevelMonitor struct {
	Bank         ManifoldSource
	Convert      MassConverter
	Baselines    map[string]float64
	BaseManifold string
	LowThreshold float64
	MinLevel     float64
	LastLevel    float64
	LastTemp     float64
}

func NewLevelMonitor(bank ManifoldSource, convert MassConverter, lowThreshold float64, minLevel float64) *LevelMonitor {
	return &LevelMonitor{
		Bank:         bank,
		Convert:      convert,
		Baselines:    map[string]float64{},
		LowThreshold: lowThreshold,
		MinLevel:     minLevel,
	}
}

func (m *LevelMonitor) Activate(manifoldID string, level float64) {
	m.BaseManifold = manifoldID
	m.Baselines[manifoldID] = level
}

func (m *LevelMonitor) OnChangeover(manifoldID string, level float64) {
	m.BaseManifold = manifoldID
	m.Baselines[manifoldID] = level
}

func (m *LevelMonitor) Record(level float64, temperature float64) {
	m.LastLevel = level
	m.LastTemp = temperature
}

func (m *LevelMonitor) EstimateRemaining() float64 {
	active := m.BaseManifold
	rate := m.Bank.RateFor(active)
	usable := m.Convert.ToMass(m.LastLevel, m.LastTemp) - m.Convert.ToMass(m.MinLevel, m.LastTemp)
	hours := usable / rate
	if hours < 0 {
		return 0
	}
	return hours
}
