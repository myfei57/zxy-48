package valve

import "time"

type Entry struct {
	Action string
	Target string
	At     time.Time
}

type SequenceLog struct {
	Entries []Entry
}

func NewSequenceLog() *SequenceLog {
	return &SequenceLog{Entries: []Entry{}}
}

func (s *SequenceLog) Append(action string, target string) {
	s.Entries = append(s.Entries, Entry{Action: action, Target: target, At: time.Now()})
}

func (s *SequenceLog) Has(action string) bool {
	for _, entry := range s.Entries {
		if entry.Action == action {
			return true
		}
	}
	return false
}

func (s *SequenceLog) Actions() []string {
	out := make([]string, 0, len(s.Entries))
	for _, entry := range s.Entries {
		out = append(out, entry.Action)
	}
	return out
}

func (s *SequenceLog) Last() string {
	if len(s.Entries) == 0 {
		return ""
	}
	return s.Entries[len(s.Entries)-1].Action
}
