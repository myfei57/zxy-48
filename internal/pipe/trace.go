package pipe

type Trace struct {
	Segments  *SegmentRegistry
	Junctions *JunctionRegistry
}

func NewTrace(segments *SegmentRegistry, junctions *JunctionRegistry) *Trace {
	return &Trace{
		Segments:  segments,
		Junctions: junctions,
	}
}

func (t *Trace) Path(fromSegment string) []string {
	path := []string{fromSegment}
	seen := map[string]bool{fromSegment: true}
	for {
		advanced := false
		for _, junction := range t.Junctions.All() {
			if junction.FromSegment == path[len(path)-1] && !seen[junction.ToSegment] {
				path = append(path, junction.ToSegment)
				seen[junction.ToSegment] = true
				advanced = true
				break
			}
		}
		if !advanced {
			break
		}
	}
	return path
}
