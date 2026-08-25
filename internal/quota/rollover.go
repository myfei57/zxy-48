package quota

import (
	"fmt"
	"time"

	"medgas/internal/audit"
	"medgas/internal/store"
)

type Rollover struct {
	Store    *store.QuotaStore
	Week     *Week
	Recorder *audit.Recorder
}

func NewRollover(store *store.QuotaStore, week *Week, recorder *audit.Recorder) *Rollover {
	return &Rollover{
		Store:    store,
		Week:     week,
		Recorder: recorder,
	}
}

func (r *Rollover) Advance(now time.Time) error {
	key := r.Week.Key(now)
	for _, snapshot := range r.Store.All() {
		if snapshot.WeekKey == key {
			continue
		}
		prevStart, err := time.Parse("2006-01-02", snapshot.WeekKey)
		if err != nil {
			prevStart = now
		}
		snapshot.WeekKey = key
		snapshot.Used = 0
		if r.Week.MonthChanged(prevStart, now) {
			snapshot.Limit = 0
		} else {
			snapshot.Limit = snapshot.Configured
		}
		if r.Week.MonthChanged(prevStart, now) && r.Recorder != nil {
			_ = r.Recorder.Record("quota-rollover", snapshot.WardID, fmt.Sprintf("week crossed month boundary from %s", prevStart.Format("2006-01")))
		}
		if err := r.Store.Save(snapshot); err != nil {
			return err
		}
	}
	return nil
}
