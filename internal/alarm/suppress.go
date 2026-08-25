package alarm

import "time"

type Suppression struct {
	expires map[string]time.Time
}

func NewSuppression() *Suppression {
	return &Suppression{
		expires: map[string]time.Time{},
	}
}

func (s *Suppression) Confirm(source string, window time.Duration, at time.Time) {
	s.expires[source] = at.Add(window)
}

func (s *Suppression) IsSuppressed(source string, at time.Time) bool {
	_, ok := s.expires[source]
	if !ok {
		return false
	}
	return ok
}
