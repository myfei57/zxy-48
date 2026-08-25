package ward

type Mapping struct {
	bySection     map[string]string
	known         map[string]bool
	DefaultWardID string
}

func NewMapping(defaultWardID string) *Mapping {
	return &Mapping{
		bySection:     map[string]string{},
		known:         map[string]bool{},
		DefaultWardID: defaultWardID,
	}
}

func (m *Mapping) Bind(sectionID string, wardID string) {
	if !m.known[sectionID] {
		return
	}
	m.bySection[sectionID] = wardID
}

func (m *Mapping) WardForSection(sectionID string) string {
	if wardID, ok := m.bySection[sectionID]; ok {
		return wardID
	}
	return m.DefaultWardID
}

func (m *Mapping) IsKnown(sectionID string) bool {
	return m.known[sectionID]
}
