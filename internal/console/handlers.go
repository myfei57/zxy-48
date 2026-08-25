package console

import (
	"context"
	"net/http"
	"time"

	"medgas/internal/ns"
	"medgas/internal/tank"
	"medgas/internal/ward"
)

func (s *Server) listBuildings(w http.ResponseWriter, r *http.Request) {
	buildingsOut := make([]map[string]any, 0)
	for _, building := range s.Deps.Buildings.All() {
		floorsOut := make([]map[string]any, 0)
		for _, floor := range building.Floors {
			roomsOut := make([]map[string]any, 0)
			for _, room := range floor.Rooms {
				roomsOut = append(roomsOut, map[string]any{
					"id":        room.ID,
					"code":      room.Code,
					"kind":      room.Kind,
					"beds":      room.Beds,
					"occupied":  room.Occupied,
					"free_beds": room.FreeBeds(),
				})
			}
			floorsOut = append(floorsOut, map[string]any{
				"id":    floor.ID,
				"code":  floor.Code,
				"rooms": roomsOut,
			})
		}
		buildingsOut = append(buildingsOut, map[string]any{
			"id":      building.ID,
			"code":    building.Code,
			"name":    building.Name,
			"address": building.Address,
			"floors":  floorsOut,
		})
	}
	writeJSON(w, http.StatusOK, buildingsOut)
}

func (s *Server) createBuilding(w http.ResponseWriter, r *http.Request) {
	var request BuildingRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	building := ns.NewBuilding(request.Code, request.Name, request.Address)
	s.Deps.Buildings.Register(building)
	writeJSON(w, http.StatusCreated, building)
}

func (s *Server) setRoomOccupancy(w http.ResponseWriter, r *http.Request) {
	var request struct {
		BuildingCode string `json:"building_code"`
		FloorCode    string `json:"floor_code"`
		RoomCode     string `json:"room_code"`
		Occupied     int    `json:"occupied"`
	}
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	location, err := s.Deps.Buildings.Resolve(request.BuildingCode, request.FloorCode, request.RoomCode)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	location.Room.SetOccupancy(request.Occupied)
	writeJSON(w, http.StatusOK, map[string]any{
		"room":      location.Room.Code,
		"occupied":  location.Room.Occupied,
		"free_beds": location.Room.FreeBeds(),
		"building":  location.Building.Name,
		"floor":     location.Floor.Code,
	})
}

func (s *Server) lookupRoom(w http.ResponseWriter, r *http.Request) {
	location, err := s.Deps.Buildings.Resolve(
		r.URL.Query().Get("building"),
		r.URL.Query().Get("floor"),
		r.URL.Query().Get("room"),
	)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"building": location.Building.Name,
		"floor":    location.Floor.Code,
		"room":     location.Room.Code,
		"beds":     location.Room.Beds,
		"free":     location.Room.FreeBeds(),
	})
}

func (s *Server) listWards(w http.ResponseWriter, r *http.Request) {
	wardsOut := make([]map[string]any, 0)
	occupancy := s.Deps.Occupancy.All()
	for _, item := range s.Deps.Wards.All() {
		buildingName := ""
		if building, ok := s.Deps.Buildings.ByID(item.BuildingID); ok {
			buildingName = building.Name
		}
		wardsOut = append(wardsOut, map[string]any{
			"id":               item.ID,
			"name":             item.Name,
			"service_type":     item.ServiceType,
			"occupancy":        s.Deps.Occupancy.Rate(item.ID),
			"nurses":           s.Deps.Roster.Nurses(item.ID),
			"building":         buildingName,
			"occupancy_detail": occupancy[item.ID],
		})
	}
	writeJSON(w, http.StatusOK, wardsOut)
}

func (s *Server) createWard(w http.ResponseWriter, r *http.Request) {
	var request WardRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item := &ward.Ward{
		Name:        request.Name,
		ServiceType: request.ServiceType,
		BuildingID:  request.BuildingID,
		FloorID:     request.FloorID,
	}
	if err := s.Deps.Wards.Add(item); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) tankReading(w http.ResponseWriter, r *http.Request) {
	var request TankReadingRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	snapshot, err := s.Deps.Stores.Tanks.Load(request.TankID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	t := tank.FromSnapshot(snapshot)
	t.SetLevel(request.Level, request.Temperature, time.Now())
	if err := s.Deps.Stores.Tanks.Save(t.ToSnapshot()); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.Deps.Monitor.RecordLevel(t, time.Now())
	writeJSON(w, http.StatusOK, map[string]any{
		"tank_id":         request.TankID,
		"level":           t.Level,
		"active_manifold": s.Deps.Bank.ActiveManifold(),
		"base_manifold":   s.Deps.Level.BaseManifold,
		"remaining_hours": s.Deps.Estimate.Remaining(),
		"usable_capacity": s.Deps.Capacity.Usable(t.Capacity),
		"switch_count":    s.Deps.Monitor.Switches,
		"seal_alerts":     s.Deps.Seal.Alerts,
		"seal_flaps":      s.Deps.Seal.Flaps,
		"mass":            s.Deps.Convert.ToMass(t.Level, t.Temperature),
		"baselines":       s.Deps.Level.Baselines,
	})
}

func (s *Server) listTanks(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Deps.Stores.Tanks.All())
}

func (s *Server) manifoldChangeover(w http.ResponseWriter, r *http.Request) {
	var request ChangeoverRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	from := s.Deps.Bank.ActiveManifold()
	if err := s.Deps.Bank.Changeover(context.Background(), request.ManifoldID, request.Level); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	to := s.Deps.Bank.ActiveManifold()
	if from != to && s.Deps.ChangeoverRecorder != nil {
		_ = s.Deps.ChangeoverRecorder.Changed(to, from, to)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"from": from,
		"to":   to,
	})
}

func (s *Server) manifoldSwitchBack(w http.ResponseWriter, r *http.Request) {
	var request SwitchBackRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.Deps.Monitor.Policy.Record(request.Level)
	allowed := s.Deps.Monitor.Policy.ShouldSwitchBack()
	if !allowed {
		writeError(w, http.StatusConflict, "switch back denied: level margin not stable")
		return
	}
	if err := s.Deps.Bank.SwitchBack(context.Background(), true); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"active_manifold": s.Deps.Bank.ActiveManifold(),
	})
}

func (s *Server) pressureRecover(w http.ResponseWriter, r *http.Request) {
	var request RecoverRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.Deps.Regulator.Recover(context.Background(), request.LinePressure); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if s.Deps.Recorder != nil {
		_ = s.Deps.Recorder.Record("pressure-recover", s.Deps.Regulator.ID, "recovery sequence completed")
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"setpoint":    s.Deps.Regulator.Setpoint.Target,
		"peak":        s.Deps.Outlet.Peak,
		"limit":       s.Deps.Outlet.Limit,
		"actions":     s.Deps.Seq.Actions(),
		"sensor":      s.Deps.Sensor.Reading,
		"outlet_open": s.Deps.Outlet.IsOpen(),
		"last_action": s.Deps.Seq.Last(),
	})
}

func (s *Server) pressureSetpoint(w http.ResponseWriter, r *http.Request) {
	var request SetpointRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.Deps.Regulator.ApplyTarget(request.Target)
	writeJSON(w, http.StatusOK, map[string]any{
		"target":  s.Deps.Regulator.Setpoint.Target,
		"applied": s.Deps.Regulator.Setpoint.Applied,
	})
}

func (s *Server) pressureReading(w http.ResponseWriter, r *http.Request) {
	var request PressureReadingRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	raised := s.Deps.Pressure.Observe(request.Reading, time.Now())
	writeJSON(w, http.StatusOK, map[string]any{
		"reading":      request.Reading,
		"alarm_raised": raised,
		"active":       len(s.Deps.Center.ActiveAlarms()),
		"threshold":    s.Deps.Pressure.Threshold,
	})
}

func (s *Server) sourceSwitch(w http.ResponseWriter, r *http.Request) {
	var request SourceSwitchRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var err error
	if request.Target == "backup" {
		err = s.Deps.Source.SwitchToBackup(context.Background())
	} else {
		err = s.Deps.Source.SwitchToPrimary(context.Background())
	}
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if s.Deps.Recorder != nil {
		_ = s.Deps.Recorder.Record("source-switch", request.Target, "source switching sequence completed")
	}
	lastAt := ""
	if n := len(s.Deps.Seq.Entries); n > 0 {
		lastAt = s.Deps.Seq.Entries[n-1].At.String()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"order":         s.Deps.Source.Order,
		"gap":           s.Deps.Hold.Gap,
		"gap_at":        s.Deps.Hold.GapAt,
		"primary_open":  s.Deps.Source.Primary.IsOpen(),
		"backup_open":   s.Deps.Source.Backup.IsOpen(),
		"last_action":   s.Deps.Seq.Last(),
		"last_entry_at": lastAt,
	})
}
