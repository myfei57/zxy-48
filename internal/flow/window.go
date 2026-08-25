package flow

import "time"

type Window struct{}

func NewWindow() *Window {
	return &Window{}
}

func (w *Window) Key(at time.Time) string {
	return at.UTC().Format("2006-01-02")
}

func (w *Window) RolledOver(prev string, next string) bool {
	return prev != next
}
