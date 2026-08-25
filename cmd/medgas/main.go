package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"medgas/internal/alarm"
	"medgas/internal/audit"
	"medgas/internal/console"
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

func envOr(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func seedNamespaces(registry *ns.Registry) {
	buildingA := ns.NewBuilding("A", "门诊楼", "东院区")
	floor1 := ns.NewFloor("F1")
	floor1.AddRoom(ns.NewRoom("R101", "诊室", 2))
	floor1.AddRoom(ns.NewRoom("R102", "抢救室", 4))
	buildingA.AddFloor(floor1)
	registry.Register(buildingA)

	buildingB := ns.NewBuilding("B", "住院楼", "东院区")
	floor2 := ns.NewFloor("F2")
	floor2.AddRoom(ns.NewRoom("R201", "护士站", 1))
	floor2.AddRoom(ns.NewRoom("R202", "病房", 6))
	buildingB.AddFloor(floor2)
	registry.Register(buildingB)
}

func seedWards(registry *ward.Registry, buildings *ns.Registry) {
	building, _ := buildings.ByCode("B")
	wardICU := &ward.Ward{ID: "ward-icu", Name: "ICU", ServiceType: "icu", BuildingID: building.ID, FloorID: "F2"}
	_ = registry.Add(wardICU)
	wardGeneral := &ward.Ward{ID: "ward-general", Name: "普外科", ServiceType: "general", BuildingID: building.ID, FloorID: "F2"}
	_ = registry.Add(wardGeneral)
	wardResp := &ward.Ward{ID: "ward-resp", Name: "呼吸科", ServiceType: "respiratory", BuildingID: building.ID, FloorID: "F2"}
	_ = registry.Add(wardResp)
}

func main() {
	dataDir := envOr("MEDGAS_DATA_DIR", "data")
	addr := envOr("MEDGAS_ADDR", ":8080")
	log.SetPrefix("medgas ")
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	stores, err := store.NewStores(dataDir, 1.0)
	if err != nil {
		log.Fatalf("init stores: %v", err)
	}

	buildings := ns.NewRegistry()
	seedNamespaces(buildings)

	wardRegistry := ward.NewRegistry()
	seedWards(wardRegistry, buildings)
	icu, _ := wardRegistry.ByName("ICU")
	general, _ := wardRegistry.ByName("普外科")
	respiratory, _ := wardRegistry.ByName("呼吸科")

	mapping := ward.NewMapping("ward-default")
	mapping.Bind("sec-main-oxygen", general.ID)
	mapping.Bind("sec-neg-suction", respiratory.ID)
	usageLedger := ward.NewUsageLedger()
	gate := ward.NewGate()
	occupancy := ward.NewOccupancy()
	roster := ward.NewRoster()
	occupancy.Update(icu.ID, 8, 8)
	occupancy.Update(general.ID, 18, 24)
	occupancy.Update(respiratory.ID, 12, 16)
	roster.Assign(icu.ID, "王护士")
	roster.Assign(general.ID, "李护士")

	var primaryTank *tank.Tank
	var backupTank *tank.Tank
	if len(stores.Tanks.All()) == 0 {
		primaryTank = tank.NewTank("一号液氧罐", "oxygen", 5000)
		backupTank = tank.NewTank("二号液氧罐", "oxygen", 5000)
		primaryTank.SetLevel(4200, 20, time.Now())
		backupTank.SetLevel(4600, 20, time.Now())
		_ = stores.Tanks.Save(primaryTank.ToSnapshot())
		_ = stores.Tanks.Save(backupTank.ToSnapshot())
	} else {
		snapshots := stores.Tanks.All()
		primarySnapshot, _ := stores.Tanks.Load(snapshots[0].ID)
		backupSnapshot, _ := stores.Tanks.Load(snapshots[1].ID)
		primaryTank = tank.FromSnapshot(primarySnapshot)
		backupTank = tank.FromSnapshot(backupSnapshot)
	}

	bank := valve.NewManifoldBank(
		valve.TankInfo{ID: primaryTank.ID, Name: primaryTank.Name, Rate: 120, Capacity: primaryTank.Capacity},
		valve.TankInfo{ID: backupTank.ID, Name: backupTank.Name, Rate: 80, Capacity: backupTank.Capacity},
	)
	convert := tank.NewConvert(stores.Density)
	levelMonitor := tank.NewLevelMonitor(bank, convert, 800, 400)
	levelMonitor.Activate(bank.ActiveManifold(), primaryTank.Level)
	policy := tank.NewSwitchBackPolicy(800, 150, 3)
	sealMonitor := valve.NewSealMonitor()
	tankMonitor := tank.NewMonitor(levelMonitor, bank, policy, sealMonitor)
	estimate := tank.NewEstimateService(levelMonitor)
	capacityPlan := tank.NewCapacityPlan(500)
	refillService := tank.NewRefillService(stores.Tanks, stores.Ledger, audit.NewRecorder(stores.Audit))

	seq := valve.NewSequenceLog()
	outlet := valve.NewOutletValve("调压出口阀", 0.5, seq, "setpoint")
	sensor := pressure.NewSensor("p-ward-a", "病区供气压力", "住院楼F2")
	setpoint := pressure.NewSetpoint()
	regulator := pressure.NewRegulator("reg-main", "主调压站", setpoint, outlet, sensor, seq, 0.5, 0.4)

	bell := alarm.NewNurseBell()
	notifier := alarm.NewNotifier()
	notifier.SetHandler(func(item *alarm.Alarm) {
		log.Printf("alarm %s source=%s message=%s", item.ID, item.Source, item.Message)
	})
	alarmCenter := alarm.NewCenter(bell, notifier)
	suppression := alarm.NewSuppression()
	pressureAlarm := pressure.NewPressureAlarm(suppression, alarmCenter, sensor, 0.5)
	pressureMonitor := pressure.NewMonitor(sensor, pressureAlarm, 0.5)
	hold := pressure.NewHoldCheck(seq)
	primaryOutlet := valve.NewOutletValve("主气源阀", 0.5, seq, "")
	backupOutlet := valve.NewOutletValve("备气源阀", 0.5, seq, "")
	sourceSwitch := valve.NewSourceSwitch(primaryOutlet, backupOutlet, seq, hold)
	escalator := alarm.NewEscalator(alarmCenter, []alarm.Window{
		{Level: 2, Deadline: 10 * time.Minute},
		{Level: 3, Deadline: 30 * time.Minute},
	})

	meter := flow.NewMeter("负压吸引站", "L/min")
	calibrate := flow.NewCalibrate(stores.Zero, meter)
	collector := flow.NewSampleCollector(stores.Zero, meter)
	totals := flow.NewTotalsEngine(collector)
	window := flow.NewWindow()

	sections := pipe.NewSectionRegistry(mapping)
	section := pipe.Section{ID: "sec-main-oxygen", Name: "中心供氧主管", Zone: "A"}
	_ = sections.AttachSection(section, general.ID)
	segmentRegistry := pipe.NewSegmentRegistry()
	_ = segmentRegistry.Add(pipe.Segment{ID: "seg-1", SectionID: "sec-main-oxygen", Diameter: 50, Length: 120, Material: "不锈钢"})
	_ = segmentRegistry.Add(pipe.Segment{ID: "seg-2", SectionID: "sec-neg-suction", Diameter: 40, Length: 90, Material: "不锈钢"})
	junctionRegistry := pipe.NewJunctionRegistry()
	_ = junctionRegistry.Add(pipe.Junction{ID: "jn-1", FromSegment: "seg-1", ToSegment: "seg-2"})
	route := pipe.NewRoute(sections, usageLedger)
	tracer := pipe.NewTrace(segmentRegistry, junctionRegistry)

	week := quota.NewWeek(time.Monday)
	rollover := quota.NewRollover(stores.Quotas, week, audit.NewRecorder(stores.Audit))
	quotaLedger := quota.NewLedger()
	capPolicy := quota.NewCapPolicy(0)
	allocator := quota.NewAllocator(stores.Quotas, quotaLedger, gate, capPolicy)
	if len(stores.Quotas.All()) == 0 {
		icuQuota := quota.NewQuota(icu.ID, 500, week.Key(time.Now()))
		_ = stores.Quotas.Save(store.QuotaSnapshot{
			WardID: icuQuota.WardID, WeekKey: icuQuota.WeekKey, Limit: icuQuota.Limit,
			Used: icuQuota.Used, Configured: icuQuota.Configured,
		})
		generalQuota := quota.NewQuota(general.ID, 900, week.Key(time.Now()))
		_ = stores.Quotas.Save(store.QuotaSnapshot{
			WardID: generalQuota.WardID, WeekKey: generalQuota.WeekKey, Limit: generalQuota.Limit,
			Used: generalQuota.Used, Configured: generalQuota.Configured,
		})
	}

	recorder := audit.NewRecorder(stores.Audit)
	changeoverRecorder := audit.NewChangeoverRecorder(recorder)
	refillRecorder := audit.NewRefillRecorder(recorder)

	deps := &console.Deps{
		Buildings:          buildings,
		Wards:              wardRegistry,
		Mapping:            mapping,
		Usage:              usageLedger,
		Gate:               gate,
		Occupancy:          occupancy,
		Roster:             roster,
		Stores:             stores,
		Bank:               bank,
		Level:              levelMonitor,
		Monitor:            tankMonitor,
		Estimate:           estimate,
		Capacity:           capacityPlan,
		Refill:             refillService,
		Convert:            convert,
		Seq:                seq,
		Outlet:             outlet,
		Sensor:             sensor,
		Regulator:          regulator,
		Hold:               hold,
		Source:             sourceSwitch,
		Pressure:           pressureMonitor,
		Alarm:              pressureAlarm,
		Center:             alarmCenter,
		Suppress:           suppression,
		Escalator:          escalator,
		Bell:               bell,
		Seal:               sealMonitor,
		Meter:              meter,
		Calibrate:          calibrate,
		Collector:          collector,
		Totals:             totals,
		Window:             window,
		Sections:           sections,
		Segments:           segmentRegistry,
		Junctions:          junctionRegistry,
		Route:              route,
		Trace:              tracer,
		Rollover:           rollover,
		QuotaLedger:        quotaLedger,
		Cap:                capPolicy,
		Allocator:          allocator,
		Recorder:           recorder,
		ChangeoverRecorder: changeoverRecorder,
		RefillRecorder:     refillRecorder,
	}

	server := console.NewServer(deps)
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("medgas listening on %s", addr)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serve: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Printf("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
}
