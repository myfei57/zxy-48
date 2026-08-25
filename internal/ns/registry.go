package ns

type Registry struct {
	byCode map[string]*Building
	byID   map[string]*Building
}

func NewRegistry() *Registry {
	return &Registry{
		byCode: map[string]*Building{},
		byID:   map[string]*Building{},
	}
}

func (r *Registry) Register(building *Building) {
	r.byCode[building.Code] = building
	r.byID[building.ID] = building
}

func (r *Registry) ByCode(code string) (*Building, bool) {
	building, ok := r.byCode[code]
	return building, ok
}

func (r *Registry) ByID(id string) (*Building, bool) {
	building, ok := r.byID[id]
	return building, ok
}

func (r *Registry) All() []*Building {
	out := make([]*Building, 0, len(r.byID))
	for _, building := range r.byID {
		out = append(out, building)
	}
	return out
}
