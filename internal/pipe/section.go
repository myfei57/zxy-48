package pipe

import (
	"fmt"

	"github.com/google/uuid"

	"medgas/internal/ward"
)

type Section struct {
	ID     string
	Name   string
	Zone   string
	WardID string
}

type SectionRegistry struct {
	sections map[string]Section
	Mapping  *ward.Mapping
}

func NewSectionRegistry(mapping *ward.Mapping) *SectionRegistry {
	return &SectionRegistry{
		sections: map[string]Section{},
		Mapping:  mapping,
	}
}

func (r *SectionRegistry) AttachSection(section Section, wardID string) error {
	if section.ID == "" {
		section.ID = uuid.NewString()
	}
	section.WardID = wardID
	r.sections[section.ID] = section
	r.Mapping.Bind(section.ID, wardID)
	return nil
}

func (r *SectionRegistry) Get(id string) (Section, error) {
	section, ok := r.sections[id]
	if !ok {
		return Section{}, fmt.Errorf("section %s not found", id)
	}
	return section, nil
}

func (r *SectionRegistry) All() []Section {
	out := make([]Section, 0, len(r.sections))
	for _, section := range r.sections {
		out = append(out, section)
	}
	return out
}
