package console

type BuildingRequest struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Address string `json:"address"`
}

type WardRequest struct {
	Name        string `json:"name"`
	ServiceType string `json:"service_type"`
	BuildingID  string `json:"building_id"`
	FloorID     string `json:"floor_id"`
}

type TankReadingRequest struct {
	TankID      string  `json:"tank_id"`
	Level       float64 `json:"level"`
	Temperature float64 `json:"temperature"`
}

type ChangeoverRequest struct {
	ManifoldID string  `json:"manifold_id"`
	Level      float64 `json:"level"`
}

type SwitchBackRequest struct {
	Level float64 `json:"level"`
}

type RecoverRequest struct {
	LinePressure float64 `json:"line_pressure"`
}

type SetpointRequest struct {
	Target float64 `json:"target"`
}

type PressureReadingRequest struct {
	Reading float64 `json:"reading"`
}

type SourceSwitchRequest struct {
	Target string `json:"target"`
}

type CalibrateRequest struct {
	Zero   float64 `json:"zero"`
	Window string  `json:"window"`
}

type SampleRequest struct {
	Raw       float64 `json:"raw"`
	Window    string  `json:"window"`
	SectionID string  `json:"section_id"`
}

type RefillRequest struct {
	RefillID string  `json:"refill_id"`
	TankID   string  `json:"tank_id"`
	AddLevel float64 `json:"add_level"`
}

type SectionRequest struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Zone   string `json:"zone"`
	WardID string `json:"ward_id"`
}

type SegmentRequest struct {
	ID        string  `json:"id"`
	SectionID string  `json:"section_id"`
	Diameter  float64 `json:"diameter"`
	Length    float64 `json:"length"`
	Material  string  `json:"material"`
}

type JunctionRequest struct {
	ID          string `json:"id"`
	FromSegment string `json:"from_segment"`
	ToSegment   string `json:"to_segment"`
}

type UsageRequest struct {
	SectionID string  `json:"section_id"`
	Volume    float64 `json:"volume"`
}

type AllocateRequest struct {
	WardID string  `json:"ward_id"`
	Volume float64 `json:"volume"`
	Week   string  `json:"week"`
}

type ConfirmRequest struct {
	Source    string `json:"source"`
	WindowMin int    `json:"window_min"`
}
