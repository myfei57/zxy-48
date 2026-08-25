package console

import (
	"medgas/internal/alarm"
	"medgas/internal/audit"
	"medgas/internal/flow"
	"medgas/internal/ns"
	"medgas/internal/pipe"
	"medgas/internal/pressure"
	"medgas/internal/quota"
	"medgas/internal/store"
	"medgas/internal/tank"
	"medgas/internal/valve"
	"medgas/internal/ward"
)

type Deps struct {
	Buildings          *ns.Registry
	Wards              *ward.Registry
	Mapping            *ward.Mapping
	Usage              *ward.UsageLedger
	Gate               *ward.Gate
	Occupancy          *ward.Occupancy
	Roster             *ward.Roster
	Stores             *store.Stores
	Bank               *valve.ManifoldBank
	Level              *tank.LevelMonitor
	Monitor            *tank.Monitor
	Estimate           *tank.EstimateService
	Capacity           *tank.CapacityPlan
	Refill             *tank.RefillService
	Convert            *tank.Convert
	Seq                *valve.SequenceLog
	Outlet             *valve.OutletValve
	Sensor             *pressure.Sensor
	Regulator          *pressure.Regulator
	Hold               *pressure.HoldCheck
	Source             *valve.SourceSwitch
	Pressure           *pressure.Monitor
	Alarm              *pressure.PressureAlarm
	Center             *alarm.Center
	Suppress           *alarm.Suppression
	Escalator          *alarm.Escalator
	Bell               *alarm.NurseBell
	Seal               *valve.SealMonitor
	Meter              *flow.Meter
	Calibrate          *flow.Calibrate
	Collector          *flow.SampleCollector
	Totals             *flow.TotalsEngine
	Window             *flow.Window
	Sections           *pipe.SectionRegistry
	Segments           *pipe.SegmentRegistry
	Junctions          *pipe.JunctionRegistry
	Route              *pipe.Route
	Trace              *pipe.Trace
	Rollover           *quota.Rollover
	QuotaLedger        *quota.Ledger
	Cap                *quota.CapPolicy
	Allocator          *quota.Allocator
	Recorder           *audit.Recorder
	ChangeoverRecorder *audit.ChangeoverRecorder
	RefillRecorder     *audit.RefillRecorder
}
