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
	expiry, ok := s.expires[source]
	if !ok {
		return false
	}
	if at.Before(expiry) {
		return true
	}
	delete(s.expires, source)
	return false
}
