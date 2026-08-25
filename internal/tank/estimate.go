package tank

type EstimateService struct {
	Monitor *LevelMonitor
}

func NewEstimateService(monitor *LevelMonitor) *EstimateService {
	return &EstimateService{Monitor: monitor}
}

func (s *EstimateService) Remaining() float64 {
	return s.Monitor.EstimateRemaining()
}
