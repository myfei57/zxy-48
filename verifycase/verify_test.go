package verifycase

import (
	"context"
	"testing"

	"medgas/internal/pressure"
	"medgas/internal/valve"
)

func TestMgValveSwitchOrder(t *testing.T) {
	seq := valve.NewSequenceLog()
	primary := valve.NewOutletValve("primary", 0.5, seq, "")
	backup := valve.NewOutletValve("backup", 0.5, seq, "")
	hold := pressure.NewHoldCheck(seq)
	switcher := valve.NewSourceSwitch(primary, backup, seq, hold)
	if err := switcher.SwitchToBackup(context.Background()); err != nil {
		t.Fatal(err)
	}
	openIdx := -1
	closeIdx := -1
	for index, step := range switcher.Order {
		if step == "open-backup" {
			openIdx = index
		}
		if step == "close-primary" {
			closeIdx = index
		}
	}
	if openIdx < 0 || closeIdx < 0 || openIdx > closeIdx {
		t.Fatalf("order = %v, want open-backup before close-primary", switcher.Order)
	}
	if hold.Gap {
		t.Fatal("supply gap detected")
	}
}
