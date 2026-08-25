package pressure

import (
	"context"
	"fmt"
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
	backupOpen := false
	for _, step := range order {
		if step == "open-backup" {
			backupOpen = true
		}
		if step == "close-primary" && !backupOpen {
			h.Gap = true
			h.GapAt = time.Now()
			return fmt.Errorf("supply gap: primary closed before backup opened")
		}
	}
	h.Seq.Append("hold-verified", fmt.Sprintf("checked=%d", h.Checked))
	return nil
}
