package audit

import "fmt"

type ChangeoverRecorder struct {
	Recorder *Recorder
}

func NewChangeoverRecorder(recorder *Recorder) *ChangeoverRecorder {
	return &ChangeoverRecorder{Recorder: recorder}
}

func (c *ChangeoverRecorder) Changed(manifoldID string, from string, to string) error {
	return c.Recorder.Record("changeover", manifoldID, fmt.Sprintf("manifold switched from %s to %s", from, to))
}
