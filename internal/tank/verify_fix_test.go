package tank

import (
	"testing"
	"time"

	"medgas/internal/valve"
)

// fakeMassConverter 恒定密度 1.0，便于直接用 level 数值验算。
type fakeMassConverter struct{}

func (fakeMassConverter) ToMass(level float64, _ float64) float64 { return level }

func TestChangeoverSwitchesBaseForEstimate(t *testing.T) {
	bank := valve.NewManifoldBank(
		valve.TankInfo{ID: "primary", Name: "一号", Rate: 120, Capacity: 5000},
		valve.TankInfo{ID: "backup", Name: "二号", Rate: 80, Capacity: 5000},
	)
	monitor := NewLevelMonitor(bank, fakeMassConverter{}, 800, 400)
	policy := NewSwitchBackPolicy(800, 150, 3)
	tankMonitor := NewMonitor(monitor, bank, policy, valve.NewSealMonitor())

	// 初始激活在一号。
	monitor.Activate(bank.ActiveManifold(), 4200)
	if monitor.BaseManifold != "primary" {
		t.Fatalf("初始 base 应为一号，实际 %s", monitor.BaseManifold)
	}

	// 录入一号低位读数，触发自动切换到二号。
	lowTank := &Tank{Level: 700, Temperature: 20}
	tankMonitor.RecordLevel(lowTank, time.Now())

	if bank.ActiveManifold() != "backup" {
		t.Fatalf("切换后激活汇流排应为二号，实际 %s", bank.ActiveManifold())
	}
	if monitor.BaseManifold != "backup" {
		t.Fatalf("切换后液位基准应跟随到二号，实际 %s", monitor.BaseManifold)
	}

	// 切换后录入二号读数，验算剩余量按二号速率(80)计算。
	monitor.Record(900, 20)
	// usable = 900 - 400 = 500；rate = 80；期望 500/80 = 6.25 小时。
	got := monitor.EstimateRemaining()
	want := 6.25
	if got != want {
		t.Fatalf("剩余量应按二号速率(80)计算得 %v，实际 %v", want, got)
	}

	// 若仍按一号(120)错误计算，会得到 500/120 ≈ 4.17，
	// 正好对应"显示4小时、实际2小时告警"的偏差方向，故需保证不再落入该区间。
	if got > 4.0 && got < 5.0 {
		t.Fatalf("剩余量仍按一号速率计算(≈%v)，基准未切换", got)
	}
}
