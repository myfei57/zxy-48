package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Server struct {
	Router chi.Router
	Deps   *Deps
}

func NewServer(deps *Deps) *Server {
	server := &Server{
		Router: chi.NewRouter(),
		Deps:   deps,
	}
	server.Router.Use(RequestLogger)
	server.Router.Use(Recoverer)
	server.routes()
	return server
}

func (s *Server) Handler() http.Handler {
	return s.Router
}

func (s *Server) routes() {
	s.Router.Get("/health", s.health)
	s.Router.Get("/api/ns/buildings", s.listBuildings)
	s.Router.Post("/api/ns/buildings", s.createBuilding)
	s.Router.Post("/api/ns/rooms", s.setRoomOccupancy)
	s.Router.Get("/api/ns/lookup", s.lookupRoom)
	s.Router.Get("/api/wards", s.listWards)
	s.Router.Post("/api/wards", s.createWard)
	s.Router.Post("/api/tanks/reading", s.tankReading)
	s.Router.Get("/api/tanks", s.listTanks)
	s.Router.Post("/api/manifolds/changeover", s.manifoldChangeover)
	s.Router.Post("/api/manifolds/switchback", s.manifoldSwitchBack)
	s.Router.Post("/api/pressure/recover", s.pressureRecover)
	s.Router.Post("/api/pressure/setpoint", s.pressureSetpoint)
	s.Router.Post("/api/pressure/reading", s.pressureReading)
	s.Router.Post("/api/valves/source-switch", s.sourceSwitch)
	s.Router.Post("/api/flow/calibrate", s.flowCalibrate)
	s.Router.Post("/api/flow/samples", s.flowSamples)
	s.Router.Get("/api/flow/totals", s.flowTotals)
	s.Router.Post("/api/tanks/refill", s.tankRefill)
	s.Router.Post("/api/pipes/sections", s.createSection)
	s.Router.Get("/api/pipes/sections", s.listSections)
	s.Router.Post("/api/pipes/segments", s.createSegment)
	s.Router.Post("/api/pipes/junctions", s.createJunction)
	s.Router.Get("/api/pipes/trace", s.pipeTrace)
	s.Router.Post("/api/pipes/usage", s.pipeUsage)
	s.Router.Post("/api/quota/rollover", s.quotaRollover)
	s.Router.Post("/api/quota/allocate", s.quotaAllocate)
	s.Router.Get("/api/quota/wards/{wardID}", s.quotaWard)
	s.Router.Post("/api/alarms/confirm", s.alarmConfirm)
	s.Router.Post("/api/alarms/{alarmID}/ack", s.alarmAcknowledge)
	s.Router.Get("/api/alarms", s.alarms)
	s.Router.Get("/api/audit/events", s.auditEvents)
}
