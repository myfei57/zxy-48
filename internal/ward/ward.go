package ward

import (
	"fmt"

	"github.com/google/uuid"

	"medgas/internal/ns"
)

type Ward struct {
	ID          string
	Name        string
	ServiceType string
	BuildingID  string
	FloorID     string
	Location    ns.Location
}

type Registry struct {
	wards  []*Ward
	byID   map[string]*Ward
	byName map[string]*Ward
}

func NewRegistry() *Registry {
	return &Registry{
		wards:  []*Ward{},
		byID:   map[string]*Ward{},
		byName: map[string]*Ward{},
	}
}

func (r *Registry) Add(ward *Ward) error {
	if _, exists := r.byName[ward.Name]; exists {
		return fmt.Errorf("ward %s already exists", ward.Name)
	}
	if ward.ID == "" {
		ward.ID = uuid.NewString()
	}
	r.wards = append(r.wards, ward)
	r.byID[ward.ID] = ward
	r.byName[ward.Name] = ward
	return nil
}

func (r *Registry) Get(id string) (*Ward, bool) {
	ward, ok := r.byID[id]
	return ward, ok
}

func (r *Registry) ByName(name string) (*Ward, bool) {
	ward, ok := r.byName[name]
	return ward, ok
}

func (r *Registry) All() []*Ward {
	return r.wards
}
