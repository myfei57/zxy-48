package tank

import (
	"context"
	"fmt"
	"time"

	"medgas/internal/audit"
	"medgas/internal/store"
)

type RefillService struct {
	Tanks  *store.TankStore
	Ledger *store.LedgerStore
	Audit  *audit.Recorder
}

func NewRefillService(tanks *store.TankStore, ledger *store.LedgerStore, recorder *audit.Recorder) *RefillService {
	return &RefillService{
		Tanks:  tanks,
		Ledger: ledger,
		Audit:  recorder,
	}
}

func (r *RefillService) Refill(ctx context.Context, refillID string, tankID string, addLevel float64, now time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	snapshot, err := r.Tanks.Load(tankID)
	if err != nil {
		return err
	}
	newLevel := snapshot.Level + addLevel
	if newLevel > snapshot.Capacity {
		return fmt.Errorf("refill for tank %s exceeds capacity %v", tankID, snapshot.Capacity)
	}
	snapshot.Level = newLevel
	snapshot.UpdatedAt = now
	if err := r.Tanks.Save(snapshot); err != nil {
		return err
	}
	if err := r.Ledger.MarkComplete(refillID, tankID, newLevel, now); err != nil {
		return err
	}
	if r.Audit != nil {
		_ = r.Audit.Record("refill", refillID, fmt.Sprintf("tank %s refilled to %v", tankID, newLevel))
	}
	return nil
}
