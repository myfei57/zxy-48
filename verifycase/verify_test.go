package verifycase

import (
	"context"
	"testing"

	"medgas/internal/store"
	"medgas/internal/tank"
	"medgas/internal/valve"
)

func TestMgTankChangeoverBaseline(t *testing.T) {
	files, err := store.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	density, err := store.NewDensityStore(files, 1.0)
	if err != nil {
		t.Fatal(err)
	}
	bank := valve.NewManifoldBank(
		valve.TankInfo{ID: "primary", Name: "一号", Rate: 120, Capacity: 5000},
		valve.TankInfo{ID: "backup", Name: "二号", Rate: 80, Capacity: 5000},
	)
	convert := tank.NewConvert(density)
	monitor := tank.NewLevelMonitor(bank, convert, 800, 400)
	monitor.Activate("primary", 4200)
	bank.SetChangeHook(monitor.OnChangeover)
	if err := bank.Changeover(context.Background(), "backup", 4600); err != nil {
		t.Fatal(err)
	}
	if monitor.Baselines["backup"] != 4600 {
		t.Fatalf("backup baseline = %v, want 4600 after changeover", monitor.Baselines["backup"])
	}
	monitor.Record(3600, 20)
	hours := monitor.EstimateRemaining()
	if hours != 40 {
		t.Fatalf("remaining hours = %v, want 40 against backup baseline", hours)
	}
}
