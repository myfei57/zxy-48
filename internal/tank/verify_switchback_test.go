package tank

import (
	"testing"
	"time"

	"medgas/internal/valve"
)

func TestSwitchBackRestoresBase(t *testing.T) {
	bank := valve.NewManifoldBank(
		valve.TankInfo{ID: "primary", Name: "一号", Rate: 120, Capacity: 5000},
		valve.TankInfo{ID: "backup", Name: "二号", Rate: 80, Capacity: 5000},
	)
	monitor := NewLevelMonitor(bank, fakeMassConverter{}, 800, 400)
	policy := NewSwitchBackPolicy(800, 150, 3)
	tankMonitor := NewMonitor(monitor, bank, policy, valve.NewSealMonitor())

	monitor.Activate(bank.ActiveManifold(), 4200)

	// 触发切到二号。
	tankMonitor.RecordLevel(&Tank{Level: 700, Temperature: 20}, time.Now())
	if monitor.BaseManifold != "backup" {
		t.Fatalf("切到二号后 base 应为二号，实际 %s", monitor.BaseManifold)
	}

	// 二号读数回升，满足稳定窗口后切回一号。
	for i := 0; i < 5; i++ {
		tankMonitor.RecordLevel(&Tank{Level: 1000, Temperature: 20}, time.Now())
	}
	if bank.ActiveManifold() != "primary" {
		t.Fatalf("回升后应切回一号，实际 %s", bank.ActiveManifold())
	}
	if monitor.BaseManifold != "primary" {
		t.Fatalf("切回一号后 base 应为一号，实际 %s", monitor.BaseManifold)
	}

	// 切回后按一号速率(120)计算剩余量。
	monitor.Record(1000, 20)
	got := monitor.EstimateRemaining()
	want := (1000 - 400) / 120.0 // 5.0
	if got != want {
		t.Fatalf("切回后剩余量应按一号速率(120)得 %v，实际 %v", want, got)
	}
}
