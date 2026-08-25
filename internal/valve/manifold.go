package valve

import (
	"context"
	"fmt"
)

type TankInfo struct {
	ID       string
	Name     string
	Rate     float64
	Capacity float64
}

type ManifoldBank struct {
	Primary  TankInfo
	Backup   TankInfo
	ActiveID string
	rates    map[string]float64
	onChange func(manifoldID string, level float64)
}

func NewManifoldBank(primary TankInfo, backup TankInfo) *ManifoldBank {
	return &ManifoldBank{
		Primary:  primary,
		Backup:   backup,
		ActiveID: primary.ID,
		rates: map[string]float64{
			primary.ID: primary.Rate,
			backup.ID:  backup.Rate,
		},
	}
}

func (b *ManifoldBank) SetChangeHook(hook func(manifoldID string, level float64)) {
	b.onChange = hook
}

func (b *ManifoldBank) ActiveManifold() string {
	return b.ActiveID
}

func (b *ManifoldBank) RateFor(manifoldID string) float64 {
	return b.rates[manifoldID]
}

func (b *ManifoldBank) Changeover(ctx context.Context, targetID string, level float64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if targetID != b.Primary.ID && targetID != b.Backup.ID {
		return fmt.Errorf("unknown manifold %s", targetID)
	}
	if targetID == b.ActiveID {
		return nil
	}
	b.ActiveID = targetID
	if b.onChange != nil {
		b.onChange(targetID, level)
	}
	return nil
}

func (b *ManifoldBank) SwitchBack(ctx context.Context, allowed bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !allowed {
		return fmt.Errorf("switch back denied: margin not stable")
	}
	if b.ActiveID == b.Primary.ID {
		return nil
	}
	b.ActiveID = b.Primary.ID
	if b.onChange != nil {
		b.onChange(b.Primary.ID, 0)
	}
	return nil
}
