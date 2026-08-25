package pipe

import "github.com/google/uuid"

type Junction struct {
	ID          string
	FromSegment string
	ToSegment   string
}

type JunctionRegistry struct {
	junctions map[string]Junction
}

func NewJunctionRegistry() *JunctionRegistry {
	return &JunctionRegistry{
		junctions: map[string]Junction{},
	}
}

func (r *JunctionRegistry) Add(junction Junction) error {
	if junction.ID == "" {
		junction.ID = uuid.NewString()
	}
	r.junctions[junction.ID] = junction
	return nil
}

func (r *JunctionRegistry) All() []Junction {
	out := make([]Junction, 0, len(r.junctions))
	for _, junction := range r.junctions {
		out = append(out, junction)
	}
	return out
}
