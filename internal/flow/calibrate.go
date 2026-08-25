package flow

import (
	"context"

	"medgas/internal/store"
)

type Calibrate struct {
	Store *store.ZeroStore
	Meter *Meter
}

func NewCalibrate(store *store.ZeroStore, meter *Meter) *Calibrate {
	return &Calibrate{
		Store: store,
		Meter: meter,
	}
}

func (c *Calibrate) Calibrate(ctx context.Context, meterID string, zero float64, windowID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.Meter.SetZero(zero)
	return c.Store.Save(meterID, zero, windowID)
}
