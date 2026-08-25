package valve

import (
	"context"
	"fmt"
	"time"
)

type OutletValve struct {
	*Valve
	Limit float64
	Peak  float64
	Gate  string
	Seq   *SequenceLog
}

func NewOutletValve(name string, limit float64, seq *SequenceLog, gate string) *OutletValve {
	return &OutletValve{
		Valve: NewValve(name),
		Limit: limit,
		Gate:  gate,
		Seq:   seq,
	}
}

func (o *OutletValve) OpenOutlet(ctx context.Context, pressure float64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if o.Gate != "" && !o.Seq.Has(o.Gate) {
		return fmt.Errorf("outlet %s refuses to open before %s", o.ID, o.Gate)
	}
	o.Open(time.Now())
	o.Seq.Append("open", o.ID)
	if pressure > o.Peak {
		o.Peak = pressure
	}
	return nil
}

func (o *OutletValve) CloseOutlet(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	o.Close(time.Now())
	o.Seq.Append("close", o.ID)
	return nil
}
