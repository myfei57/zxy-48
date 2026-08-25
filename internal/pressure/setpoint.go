package pressure

type Setpoint struct {
	Target  float64
	Applied bool
}

func NewSetpoint() *Setpoint {
	return &Setpoint{}
}

func (s *Setpoint) Set(target float64) {
	s.Target = target
	s.Applied = true
}

func (s *Setpoint) Clear() {
	s.Applied = false
}
