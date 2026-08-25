package ward

type Roster struct {
	nurses map[string][]string
}

func NewRoster() *Roster {
	return &Roster{nurses: map[string][]string{}}
}

func (r *Roster) Assign(wardID string, nurse string) {
	r.nurses[wardID] = append(r.nurses[wardID], nurse)
}

func (r *Roster) Nurses(wardID string) []string {
	return r.nurses[wardID]
}
