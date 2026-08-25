package audit

import "fmt"

type RefillRecorder struct {
	Recorder *Recorder
}

func NewRefillRecorder(recorder *Recorder) *RefillRecorder {
	return &RefillRecorder{Recorder: recorder}
}

func (r *RefillRecorder) Completed(refillID string, tankID string, level float64) error {
	return r.Recorder.Record("refill", refillID, fmt.Sprintf("tank %s refilled to %v", tankID, level))
}
