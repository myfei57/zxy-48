package verifycase

import (
	"context"
	"testing"
	"time"

	"medgas/internal/tank"
	"medgas/internal/valve"
)

func TestMgTankSwitchBackHysteresis(t *testing.T) {
	bank := valve.NewManifoldBank(
		valve.TankInfo{ID: "primary", Name: "一号", Rate: 120, Capacity: 5000},
		valve.TankInfo{ID: "backup", Name: "二号", Rate: 80, Capacity: 5000},
	)
	level := tank.NewLevelMonitor(bank, nil, 60, 10)
	policy := tank.NewSwitchBackPolicy(60, 5, 3)
	seal := valve.NewSealMonitor()
	monitor := tank.NewMonitor(level, bank, policy, seal)
	if err := bank.Changeover(context.Background(), "backup", 100); err != nil {
		t.Fatal(err)
	}
	target := tank.NewTank("二号", "oxygen", 200)
	target.SetLevel(61, 20, time.Now())
	monitor.RecordLevel(target, time.Now())
	if bank.ActiveManifold() != "backup" {
		t.Fatalf("switched back on a single tick above threshold, active = %s", bank.ActiveManifold())
	}
}
