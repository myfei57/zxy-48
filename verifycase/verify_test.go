package verifycase

import (
	"testing"
	"time"

	"medgas/internal/alarm"
	"medgas/internal/pressure"
)

func TestMgAlarmSuppressionExpiry(t *testing.T) {
	bell := alarm.NewNurseBell()
	notifier := alarm.NewNotifier()
	center := alarm.NewCenter(bell, notifier)
	suppression := alarm.NewSuppression()
	sensor := pressure.NewSensor("p-ward-a", "pressure", "ward")
	pressureAlarm := pressure.NewPressureAlarm(suppression, center, sensor, 0.5)
	base := time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)
	if !pressureAlarm.OnAbnormal(0.9, base) {
		t.Fatal("first abnormal not raised")
	}
	suppression.Confirm(sensor.ID, time.Hour, base)
	if !pressureAlarm.OnAbnormal(1.0, base.Add(2*time.Hour)) {
		t.Fatal("re-alarm suppressed after expiry")
	}
	if len(center.ActiveAlarms()) != 2 {
		t.Fatalf("active alarms = %d, want 2", len(center.ActiveAlarms()))
	}
}
