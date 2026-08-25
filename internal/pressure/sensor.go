package pressure

type Sensor struct {
	ID       string
	Name     string
	Location string
	Reading  float64
	History  []float64
}

func NewSensor(id string, name string, location string) *Sensor {
	return &Sensor{
		ID:       id,
		Name:     name,
		Location: location,
		History:  []float64{},
	}
}

func (s *Sensor) Record(reading float64) {
	s.Reading = reading
	s.History = append(s.History, reading)
}
