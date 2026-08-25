package api

import (
	"net/http"

	"github.com/wyw14/cry-114/internal/breakout"
)

func (s *Server) listBreakouts(writer http.ResponseWriter, request *http.Request) {
	events := s.deps.Detector.Events()
	stopped := make(map[string]bool)
	for _, event := range events {
		stopped[event.Strand.String()] = s.deps.Emergency.IsStopped(event.Strand)
	}
	writeJSON(writer, http.StatusOK, map[string]any{"breakouts": events, "stops": s.deps.Emergency.Stops(), "stopped_by_strand": stopped})
}

func (s *Server) detectBreakout(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		breakout.Signal
		Global bool `json:"global"`
	}
	if err := readJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if input.Signal.ObservedAt.IsZero() {
		input.Signal.ObservedAt = s.deps.Clock.Now()
	}
	event, triggered, err := s.deps.Detector.Observe(input.Signal)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if !triggered {
		writeJSON(writer, http.StatusAccepted, map[string]any{"triggered": false, "event": event})
		return
	}
	var result breakout.CoordinationResult
	if input.Global {
		result, err = s.deps.Breakout.HandleSequence(event)
	} else {
		result, err = s.deps.Breakout.HandleStrand(event)
	}
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"triggered": true, "coordination": result, "target_count": result.Targets.Count(), "contains_trigger": result.Targets.Contains(event.Strand)})
}
