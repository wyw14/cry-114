package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/monitor"
	"github.com/wyw14/cry-114/internal/sequence"
	"github.com/wyw14/cry-114/internal/tundish"
	"github.com/wyw14/cry-114/internal/withdrawal"
)

func (s *Server) listLadles(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"attempts": s.deps.Ladles.Attempts(), "commands": s.deps.Ladles.Commands(), "reservations": s.deps.Reservations.Snapshot(), "available_capacity_t": s.deps.LadleChange.AvailableCapacity()})
}

func (s *Server) beginLadleChange(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		SequenceID string  `json:"sequence_id"`
		Strand     string  `json:"strand"`
		Ladle      string  `json:"ladle"`
		CapacityT  float64 `json:"capacity_t"`
	}
	if err := readJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	sequenceID, err := requireSequenceID(input.SequenceID)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	strand, err := model.NormalizeStrand(input.Strand)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	ticket, err := s.deps.LadleChange.Begin(sequenceID, strand, input.Ladle, input.CapacityT)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, ticket)
}

func (s *Server) completeLadleChange(writer http.ResponseWriter, request *http.Request) {
	attemptID := chi.URLParam(request, "attemptID")
	attempt, ok := s.deps.Ladles.Get(attemptID)
	if !ok {
		writeError(writer, http.StatusNotFound, errors.New("ladle change attempt not found"))
		return
	}
	reservation, ok := s.deps.Reservations.Get(attemptID)
	if !ok {
		writeError(writer, http.StatusNotFound, errors.New("tundish reservation not found"))
		return
	}
	facts := make(chan model.DeviceFact, 1)
	facts <- model.DeviceFact{Device: attempt.Command.Device, SequenceID: attempt.SequenceID, Heat: attempt.Heat, Strand: attempt.Strand, Epoch: attempt.Command.Epoch, Healthy: true, Value: 1, ObservedAt: s.deps.Clock.Now()}
	close(facts)
	completed, err := s.deps.Ladles.Wait(request.Context(), attemptID, facts)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	ticket := sequence.LadleChangeTicket{Attempt: completed, Reservation: reservation, CreatedAt: attempt.StartedAt}
	if err := s.deps.LadleChange.Complete(ticket); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"attempt": completed, "reservation_state": "committed"})
}

func (s *Server) failLadleChange(writer http.ResponseWriter, request *http.Request) {
	attemptID := chi.URLParam(request, "attemptID")
	attempt, ok := s.deps.Ladles.Get(attemptID)
	if !ok {
		writeError(writer, http.StatusNotFound, errors.New("ladle change attempt not found"))
		return
	}
	reservation, ok := s.deps.Reservations.Get(attemptID)
	if !ok {
		writeError(writer, http.StatusNotFound, errors.New("tundish reservation not found"))
		return
	}
	ticket := sequence.LadleChangeTicket{Attempt: attempt, Reservation: reservation, CreatedAt: s.deps.Clock.Now()}
	if err := s.deps.LadleChange.Fail(ticket, "operator reported device failure"); err == nil {
		writeError(writer, http.StatusConflict, errors.New("ladle change failure was not recorded"))
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"attempt_id": attemptID, "released": true})
}

func (s *Server) applyQuality(writer http.ResponseWriter, request *http.Request) {
	if request.ContentLength <= 0 || request.ContentLength > 1<<20 {
		writeError(writer, http.StatusBadRequest, errors.New("quality payload size is invalid"))
		return
	}
	payload, err := io.ReadAll(io.LimitReader(request.Body, 1<<20))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	slab, err := s.deps.SlabQuality.ApplyPayload(payload)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, slab)
}

func (s *Server) listQuality(writer http.ResponseWriter, request *http.Request) {
	sequenceValue := request.URL.Query().Get("sequence_id")
	strandValue := request.URL.Query().Get("strand")
	startValue := request.URL.Query().Get("start_meter")
	endValue := request.URL.Query().Get("end_meter")
	if sequenceValue != "" || strandValue != "" || startValue != "" || endValue != "" {
		sequenceID, err := requireSequenceID(sequenceValue)
		if err != nil {
			writeError(writer, http.StatusBadRequest, err)
			return
		}
		strand, err := model.NormalizeStrand(strandValue)
		if err != nil {
			writeError(writer, http.StatusBadRequest, err)
			return
		}
		start, err := strconv.ParseFloat(startValue, 64)
		if err != nil {
			writeError(writer, http.StatusBadRequest, err)
			return
		}
		end, err := strconv.ParseFloat(endValue, 64)
		if err != nil {
			writeError(writer, http.StatusBadRequest, err)
			return
		}
		slabRange := model.SlabRange{StartMeter: start, EndMeter: end}
		result, err := s.deps.Quality.Require(sequenceID, strand, slabRange)
		if err != nil {
			writeError(writer, http.StatusNotFound, err)
			return
		}
		route, routePresent := s.deps.Routing.Get(sequenceID, strand, slabRange)
		writeJSON(writer, http.StatusOK, map[string]any{"result": result, "route": route, "route_present": routePresent})
		return
	}
	results := s.deps.Quality.List()
	overlaps := 0
	for left := range results {
		for right := left + 1; right < len(results); right++ {
			if results[left].SequenceID == results[right].SequenceID && results[left].Strand == results[right].Strand && results[left].Range.Overlaps(results[right].Range) {
				overlaps++
			}
		}
	}
	writeJSON(writer, http.StatusOK, map[string]any{"results": results, "result_count": s.deps.Quality.Count(), "routes": s.deps.Routing.List(), "slabs": s.deps.SlabQuality.Slabs(), "overlapping_ranges": overlaps})
}

func (s *Server) applyQualityResult(writer http.ResponseWriter, request *http.Request) {
	var result model.QualityResult
	if err := readJSON(request, &result); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	slab, err := s.deps.SlabQuality.ApplyResult(result)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, slab)
}

func (s *Server) applyOscillation(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		Strand    string  `json:"strand"`
		Frequency float64 `json:"frequency"`
		StrokeMM  float64 `json:"stroke_mm"`
	}
	if err := readJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	strand, err := model.NormalizeStrand(input.Strand)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	setpoint, err := s.deps.Oscillation.Apply(strand, input.Frequency, input.StrokeMM)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	current, present := s.deps.Oscillation.Current(strand)
	writeJSON(writer, http.StatusAccepted, map[string]any{"setpoint": setpoint, "current": current, "present": present, "variation": s.deps.Oscillation.Variation(strand), "samples": s.deps.Oscillation.Samples(strand)})
}

func (s *Server) applyCooling(writer http.ResponseWriter, request *http.Request) {
	var target model.CoolingTarget
	if err := readJSON(request, &target); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	state, err := s.deps.CoolingZones.Apply(target)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, state)
}

func (s *Server) listCooling(writer http.ResponseWriter, request *http.Request) {
	zones := s.deps.CoolingZones.Snapshot()
	updates := make(map[string]time.Time, len(zones))
	for _, zone := range zones {
		updatedAt, _ := s.deps.CoolingZones.LastUpdated(zone.Target.Strand, zone.Target.Zone)
		updates[zone.Target.Strand.String()+":"+zone.Target.Zone] = updatedAt
	}
	writeJSON(writer, http.StatusOK, map[string]any{"header": s.deps.StrandStop.ActiveShares(), "available_lpm": s.deps.CoolingHeader.Available(), "zones": zones, "last_updated": updates})
}

func (s *Server) monitorSnapshot(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.deps.Status.Snapshot())
}

func (s *Server) readEvents(writer http.ResponseWriter, request *http.Request) {
	consumer := request.URL.Query().Get("consumer")
	if consumer == "" {
		consumer = "web"
	}
	limit, _ := strconv.Atoi(request.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 20
	}
	if rewindValue := request.URL.Query().Get("rewind"); rewindValue != "" {
		offset, err := strconv.ParseInt(rewindValue, 10, 64)
		if err != nil || s.deps.Events.Rewind(consumer, offset) != nil {
			writeError(writer, http.StatusBadRequest, errors.New("event rewind offset is invalid"))
			return
		}
	}
	events, cursor, err := s.deps.Events.Read(consumer, limit)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	decoded := make([]map[string]any, 0, len(events))
	for _, commit := range events {
		var payload any
		if err := commit.Event.Decode(&payload); err != nil {
			payload = map[string]any{"decode_error": err.Error()}
		}
		decoded = append(decoded, map[string]any{"offset": commit.Offset, "strand": monitor.EventStrand(commit), "payload": payload, "event": commit.Event})
	}
	writeJSON(writer, http.StatusOK, map[string]any{"events": decoded, "cursor": cursor, "current_cursor": s.deps.Events.Cursor(consumer), "partitions": s.deps.Events.Partitions()})
}

func (s *Server) configSnapshot(writer http.ResponseWriter, request *http.Request) {
	minimum, maximum := s.deps.TundishLevels.Range()
	speedMinimum, speedMaximum := s.deps.Setpoints.Range()
	temperatureLimit, dropLimit := s.deps.Detector.Limits()
	writeJSON(writer, http.StatusOK, map[string]any{
		"mold_low_level_mm":         s.deps.MoldState.Threshold(),
		"mold_control_threshold_mm": s.deps.MoldControl.Threshold(),
		"mold_spread_limit_mm":      s.deps.MoldReceiver.Limit(),
		"tundish_level_t":           map[string]float64{"minimum": minimum, "maximum": maximum},
		"cooling_header":            s.deps.CoolingHeader.Name(),
		"interlock_rules":           s.deps.Interlock.Rules(),
		"withdrawal_speed":          map[string]float64{"minimum": speedMinimum, "maximum": speedMaximum},
		"breakout_limits":           map[string]float64{"temperature_c": temperatureLimit, "level_drop_mm": dropLimit},
		"quality_payload_limit":     s.deps.Decoder.Limit(),
		"clock":                     s.deps.Clock.Now(),
	})
}

func (s *Server) runManualAdjustment(ctx context.Context, strand model.StrandID, speed float64) error {
	request, err := s.deps.Manual.NewRequest(strand, speed, 0)
	if err != nil {
		return err
	}
	ack := make(chan bool, 1)
	ack <- true
	_, err = s.deps.Manual.Adjust(ctx, request, ack)
	return err
}

func (s *Server) manualAdjustment(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		Strand string  `json:"strand"`
		Speed  float64 `json:"speed"`
	}
	if err := readJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	strand, err := model.NormalizeStrand(input.Strand)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if err := s.runManualAdjustment(request.Context(), strand, input.Speed); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	setpoint, _ := s.deps.Withdrawal.Current(strand)
	writeJSON(writer, http.StatusAccepted, setpoint)
}

func (s *Server) releaseManualAdjustment(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		ID     string  `json:"id"`
		Strand string  `json:"strand"`
		Speed  float64 `json:"speed"`
	}
	if err := readJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	strand, err := model.NormalizeStrand(input.Strand)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	released := s.deps.Manual.Release(withdrawal.ManualRequest{ID: input.ID, Strand: strand, Speed: input.Speed})
	writeJSON(writer, http.StatusOK, map[string]any{"released": released})
}

func (s *Server) listTundish(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"levels": s.deps.TundishLevels.SequenceIDs(), "reservations": s.deps.Reservations.Snapshot()})
}

func (s *Server) recordTundish(writer http.ResponseWriter, request *http.Request) {
	var input tundish.LevelSample
	if err := readJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if input.ObservedAt.IsZero() {
		input.ObservedAt = s.deps.Clock.Now()
	}
	if err := s.deps.TundishLevels.Record(input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"sample": input, "safe_for_change": s.deps.TundishLevels.SafeForChange(input.SequenceID)})
}

func (s *Server) startTailout(writer http.ResponseWriter, request *http.Request) {
	sequenceID, err := requireSequenceID(chi.URLParam(request, "sequenceID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input struct {
		DurationSeconds int64 `json:"duration_seconds"`
	}
	if err := readJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	state, err := s.deps.Tailouts.Start(sequenceID, time.Duration(input.DurationSeconds)*time.Second)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"tailout": state, "remaining": state.Remaining(s.deps.Clock.Now()).String(), "tracked_remaining": s.deps.Tailouts.Remaining(sequenceID).String()})
}

func (s *Server) getTailout(writer http.ResponseWriter, request *http.Request) {
	sequenceID, err := requireSequenceID(chi.URLParam(request, "sequenceID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	state, ok := s.deps.Tailouts.Snapshot(sequenceID)
	if !ok {
		writeError(writer, http.StatusNotFound, errors.New("tailout state not found"))
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"tailout": state, "remaining": state.Remaining(s.deps.Clock.Now()).String()})
}

func (s *Server) completeTailout(writer http.ResponseWriter, request *http.Request) {
	sequenceID, err := requireSequenceID(chi.URLParam(request, "sequenceID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"completed": s.deps.Tailouts.Complete(sequenceID)})
}
