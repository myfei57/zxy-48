package quota

import "time"

type Week struct {
	Start time.Weekday
}

func NewWeek(start time.Weekday) *Week {
	return &Week{Start: start}
}

func (w *Week) Key(at time.Time) string {
	at = at.UTC()
	offset := (int(at.Weekday()) - int(w.Start) + 7) % 7
	start := at.AddDate(0, 0, -offset)
	return start.Format("2006-01-02")
}

func (w *Week) MonthChanged(prev time.Time, next time.Time) bool {
	return prev.UTC().Format("2006-01") != next.UTC().Format("2006-01")
}
