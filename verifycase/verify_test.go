package verifycase

import (
	"testing"
	"time"

	"medgas/internal/audit"
	"medgas/internal/quota"
	"medgas/internal/store"
	"medgas/internal/ward"
)

func TestMgWardQuotaRollover(t *testing.T) {
	files, err := store.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	quotas, err := store.NewQuotaStore(files)
	if err != nil {
		t.Fatal(err)
	}
	week := quota.NewWeek(time.Monday)
	marchTime := time.Date(2026, 3, 31, 10, 0, 0, 0, time.UTC)
	marchWeek := week.Key(marchTime)
	if err := quotas.Save(store.QuotaSnapshot{
		WardID: "icu", WeekKey: marchWeek, Limit: 500, Used: 100, Configured: 500,
	}); err != nil {
		t.Fatal(err)
	}
	auditStore, err := store.NewAuditStore(files, 100)
	if err != nil {
		t.Fatal(err)
	}
	rollover := quota.NewRollover(quotas, week, audit.NewRecorder(auditStore))
	aprilTime := time.Date(2026, 4, 7, 10, 0, 0, 0, time.UTC)
	if err := rollover.Advance(aprilTime); err != nil {
		t.Fatal(err)
	}
	snapshot, err := quotas.Load("icu")
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Limit != 500 {
		t.Fatalf("limit = %v after month rollover, want 500", snapshot.Limit)
	}
	gate := ward.NewGate()
	if err := gate.CheckAllowance(50, snapshot.Limit, snapshot.Configured); err != nil {
		t.Fatalf("ICU allowance denied after rollover: %v", err)
	}
}
