package quota

import (
	"fmt"
	"time"

	"medgas/internal/store"
	"medgas/internal/ward"
)

type Allocator struct {
	Store  *store.QuotaStore
	Ledger *Ledger
	Gate   *ward.Gate
	Cap    *CapPolicy
}

func NewAllocator(store *store.QuotaStore, ledger *Ledger, gate *ward.Gate, cap *CapPolicy) *Allocator {
	return &Allocator{
		Store:  store,
		Ledger: ledger,
		Gate:   gate,
		Cap:    cap,
	}
}

func (a *Allocator) Allocate(wardID string, volume float64, week string, at time.Time) error {
	snapshot, err := a.Store.Load(wardID)
	if err != nil {
		return err
	}
	if snapshot.WeekKey != week {
		return fmt.Errorf("week %s does not match quota week %s", week, snapshot.WeekKey)
	}
	limit := a.Cap.EffectiveLimit(snapshot.Limit)
	quotaObj := &Quota{
		WardID:     snapshot.WardID,
		WeekKey:    snapshot.WeekKey,
		Limit:      limit,
		Used:       snapshot.Used,
		Configured: snapshot.Configured,
	}
	if !quotaObj.CanAllocate(volume) {
		return fmt.Errorf("quota for ward %s exceeded: requested %v, remaining %v", wardID, volume, quotaObj.Remaining())
	}
	if err := a.Gate.CheckAllowance(volume, limit, snapshot.Configured); err != nil {
		return err
	}
	snapshot.Used += volume
	if err := a.Store.Save(snapshot); err != nil {
		return err
	}
	a.Ledger.Add(UsageEntry{WardID: wardID, Week: week, Volume: volume, At: at})
	return nil
}

func (a *Allocator) Snapshot(wardID string) (store.QuotaSnapshot, error) {
	return a.Store.Load(wardID)
}
