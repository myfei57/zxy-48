package pipe

import "github.com/google/uuid"

type Segment struct {
	ID        string
	SectionID string
	Diameter  float64
	Length    float64
	Material  string
}

type SegmentRegistry struct {
	segments map[string]Segment
}

func NewSegmentRegistry() *SegmentRegistry {
	return &SegmentRegistry{
		segments: map[string]Segment{},
	}
}

func (r *SegmentRegistry) Add(segment Segment) error {
	if segment.ID == "" {
		segment.ID = uuid.NewString()
	}
	r.segments[segment.ID] = segment
	return nil
}

func (r *SegmentRegistry) BySection(sectionID string) []Segment {
	out := []Segment{}
	for _, segment := range r.segments {
		if segment.SectionID == sectionID {
			out = append(out, segment)
		}
	}
	return out
}

func (r *SegmentRegistry) All() []Segment {
	out := make([]Segment, 0, len(r.segments))
	for _, segment := range r.segments {
		out = append(out, segment)
	}
	return out
}
