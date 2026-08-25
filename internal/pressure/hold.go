package pressure

import (
	"context"
	"time"

	"medgas/internal/valve"
)

type HoldCheck struct {
	Gap     bool
	GapAt   time.Time
	Checked int
	Seq     *valve.SequenceLog
}

func NewHoldCheck(seq *valve.SequenceLog) *HoldCheck {
	return &HoldCheck{
		Seq: seq,
	}
}

func (h *HoldCheck) VerifyHold(ctx context.Context, order []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	h.Checked++
	return nil
}
