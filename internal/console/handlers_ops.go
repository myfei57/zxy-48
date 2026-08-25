package console

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"medgas/internal/pipe"
	"medgas/internal/store"
)

func (s *Server) flowCalibrate(w http.ResponseWriter, r *http.Request) {
	var request CalibrateRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.Deps.Calibrate.Calibrate(context.Background(), s.Deps.Meter.ID, request.Zero, request.Window); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"meter_id":    s.Deps.Meter.ID,
		"zero":        s.Deps.Meter.Zero,
		"window":      request.Window,
		"unit":        s.Deps.Meter.Unit,
		"zero_window": s.Deps.Stores.Zero.WindowFor(s.Deps.Meter.ID),
	})
}

func (s *Server) flowSamples(w http.ResponseWriter, r *http.Request) {
	var request SampleRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	now := time.Now()
	sample := s.Deps.Collector.AddSample(request.Raw, request.Window, now)
	prevWindow := ""
	if n := len(s.Deps.Collector.Samples); n > 1 {
		prevWindow = s.Deps.Collector.Samples[n-2].Window
	}
	rolled := s.Deps.Window.RolledOver(prevWindow, request.Window)
	book := s.Deps.Route.BookUsage(request.SectionID, sample.Adjusted, now)
	week := s.Deps.Rollover.Week.Key(now)
	if err := s.Deps.Allocator.Allocate(book.WardID, sample.Adjusted, week, now); err != nil {
		writeError(w, http.StatusPaymentRequired, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"sample":      sample,
		"meter_id":    sample.MeterID,
		"raw":         sample.Raw,
		"at":          sample.At,
		"rolled_over": rolled,
		"booking":     book,
		"week":        week,
	})
}

func (s *Server) flowTotals(w http.ResponseWriter, r *http.Request) {
	window := r.URL.Query().Get("window")
	if window == "" {
		window = s.Deps.Window.Key(time.Now())
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"window": window,
		"total":  s.Deps.Totals.TotalForWindow(window),
	})
}

func (s *Server) tankRefill(w http.ResponseWriter, r *http.Request) {
	var request RefillRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.Deps.Refill.Refill(context.Background(), request.RefillID, request.TankID, request.AddLevel, time.Now()); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	record, _ := s.Deps.Stores.Ledger.Get(request.RefillID)
	if s.Deps.RefillRecorder != nil {
		_ = s.Deps.RefillRecorder.Completed(request.RefillID, request.TankID, record.Level)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"record":      record,
		"refill_id":   record.RefillID,
		"tank_id":     record.TankID,
		"level":       record.Level,
		"complete":    record.Complete,
		"at":          record.At,
		"ledger_size": len(s.Deps.Stores.Ledger.All()),
	})
}

func (s *Server) createSection(w http.ResponseWriter, r *http.Request) {
	var request SectionRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	section := pipe.Section{ID: request.ID, Name: request.Name, Zone: request.Zone}
	if err := s.Deps.Sections.AttachSection(section, request.WardID); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	saved, _ := s.Deps.Sections.Get(section.ID)
	_ = s.Deps.Stores.Pipes.Save(store.SectionSnapshot{
		ID:     saved.ID,
		Name:   saved.Name,
		Zone:   saved.Zone,
		WardID: saved.WardID,
	})
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) listSections(w http.ResponseWriter, r *http.Request) {
	sectionsOut := make([]map[string]any, 0)
	for _, section := range s.Deps.Sections.All() {
		sectionsOut = append(sectionsOut, map[string]any{
			"id":            section.ID,
			"name":          section.Name,
			"zone":          section.Zone,
			"ward_id":       section.WardID,
			"segment_count": len(s.Deps.Segments.BySection(section.ID)),
			"mapped":        s.Deps.Mapping.IsKnown(section.ID),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"sections":  sectionsOut,
		"persisted": len(s.Deps.Stores.Pipes.All()),
	})
}

func (s *Server) createSegment(w http.ResponseWriter, r *http.Request) {
	var request SegmentRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	segment := pipe.Segment{
		ID:        request.ID,
		SectionID: request.SectionID,
		Diameter:  request.Diameter,
		Length:    request.Length,
		Material:  request.Material,
	}
	if err := s.Deps.Segments.Add(segment); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, segment)
}

func (s *Server) createJunction(w http.ResponseWriter, r *http.Request) {
	var request JunctionRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	junction := pipe.Junction{
		ID:          request.ID,
		FromSegment: request.FromSegment,
		ToSegment:   request.ToSegment,
	}
	if err := s.Deps.Junctions.Add(junction); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, junction)
}

func (s *Server) pipeTrace(w http.ResponseWriter, r *http.Request) {
	from := r.URL.Query().Get("from")
	if from == "" {
		writeError(w, http.StatusBadRequest, "missing from segment")
		return
	}
	writeJSON(w, http.StatusOK, s.Deps.Trace.Path(from))
}

func (s *Server) pipeUsage(w http.ResponseWriter, r *http.Request) {
	var request UsageRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	book := s.Deps.Route.BookUsage(request.SectionID, request.Volume, time.Now())
	writeJSON(w, http.StatusOK, map[string]any{
		"booking":    book,
		"ward_total": s.Deps.Route.TotalForWard(book.WardID),
		"ward_usage": s.Deps.Usage.Total(book.WardID),
		"at":         book.At,
	})
}

func (s *Server) quotaRollover(w http.ResponseWriter, r *http.Request) {
	if err := s.Deps.Rollover.Advance(time.Now()); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"week":   s.Deps.Rollover.Week.Key(time.Now()),
		"quotas": len(s.Deps.Stores.Quotas.All()),
	})
}

func (s *Server) quotaAllocate(w http.ResponseWriter, r *http.Request) {
	var request AllocateRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.Deps.Allocator.Allocate(request.WardID, request.Volume, request.Week, time.Now()); err != nil {
		writeError(w, http.StatusPaymentRequired, err.Error())
		return
	}
	snapshot, _ := s.Deps.Allocator.Snapshot(request.WardID)
	writeJSON(w, http.StatusOK, map[string]any{
		"snapshot":  snapshot,
		"remaining": snapshot.Limit - snapshot.Used,
	})
}

func (s *Server) quotaWard(w http.ResponseWriter, r *http.Request) {
	wardID := chi.URLParam(r, "wardID")
	snapshot, err := s.Deps.Allocator.Snapshot(wardID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"snapshot":        snapshot,
		"effective_limit": s.Deps.Cap.EffectiveLimit(snapshot.Limit),
		"week_total":      s.Deps.QuotaLedger.WeekTotal(wardID, snapshot.WeekKey),
		"allowance_ok":    s.Deps.Gate.CheckAllowance(1, snapshot.Limit, snapshot.Configured) == nil,
		"entries":         s.Deps.QuotaLedger.All(),
	})
}

func (s *Server) alarmConfirm(w http.ResponseWriter, r *http.Request) {
	var request ConfirmRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	now := time.Now()
	window := time.Duration(request.WindowMin) * time.Minute
	s.Deps.Suppress.Confirm(request.Source, window, now)
	writeJSON(w, http.StatusOK, map[string]any{
		"source":  request.Source,
		"expires": now.Add(window),
	})
}

func (s *Server) alarmAcknowledge(w http.ResponseWriter, r *http.Request) {
	alarmID := chi.URLParam(r, "alarmID")
	item, ok := s.Deps.Center.Get(alarmID)
	if !ok {
		writeError(w, http.StatusNotFound, "alarm not found")
		return
	}
	acknowledged := s.Deps.Center.Acknowledge(alarmID)
	writeJSON(w, http.StatusOK, map[string]any{
		"id":           item.ID,
		"source":       item.Source,
		"acknowledged": acknowledged,
	})
}

func (s *Server) alarms(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	active := s.Deps.Center.ActiveAlarms()
	out := make([]map[string]any, 0, len(active))
	for _, item := range active {
		level := s.Deps.Escalator.Escalate(item, now)
		out = append(out, map[string]any{
			"id":        item.ID,
			"source":    item.Source,
			"message":   item.Message,
			"severity":  item.Severity,
			"level":     level,
			"raised_at": item.RaisedAt,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"alarms":     out,
		"bell_rings": s.Deps.Bell.Rings,
	})
}

func (s *Server) auditEvents(w http.ResponseWriter, r *http.Request) {
	limit := 100
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	events := s.Deps.Recorder.Recent(limit)
	kindCounts := map[string]int{}
	lastAt := ""
	for _, event := range events {
		kindCounts[event.Kind]++
		_ = event.TargetID
		lastAt = event.At.String()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"events":        events,
		"count":         len(events),
		"kind_counts":   kindCounts,
		"last_event_at": lastAt,
	})
}
