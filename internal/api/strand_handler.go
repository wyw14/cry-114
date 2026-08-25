package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-114/internal/model"
)

func (s *Server) listStrands(writer http.ResponseWriter, request *http.Request) {
	strands := make([]map[string]any, 0)
	for _, sequence := range s.deps.Sequences.List() {
		for _, strand := range sequence.Strands {
			setpoint, levelValue, combined := s.deps.Withdrawal.SpeedSnapshot(strand.ID)
			share, _ := s.deps.StrandStop.CoolingShare(strand.ID)
			level, _ := s.deps.MoldState.Snapshot(strand.ID)
			interlockDecision, interlockPresent := s.deps.Interlock.Latest(strand.ID)
			strands = append(strands, map[string]any{"sequence_id": sequence.ID, "heat": sequence.Heat, "strand": strand, "speed": setpoint, "cooling": share, "mold": level, "combined_level_mm": levelValue, "combined_snapshot": combined, "interlock": interlockDecision, "interlock_present": interlockPresent})
		}
	}
	writeJSON(writer, http.StatusOK, map[string]any{"strands": strands})
}

func (s *Server) stopStrand(writer http.ResponseWriter, request *http.Request) {
	strand, err := model.NormalizeStrand(chi.URLParam(request, "strandID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input struct {
		SequenceID string `json:"sequence_id"`
		Emergency  bool   `json:"emergency"`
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
	sequence, err := s.deps.StrandStop.Stop(sequenceID, strand, input.Emergency)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, sequence)
}

func (s *Server) receiveMoldSample(writer http.ResponseWriter, request *http.Request) {
	var sample model.MoldSample
	if err := readJSON(request, &sample); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if sample.ObservedAt.IsZero() {
		sample.ObservedAt = s.deps.Clock.Now()
	}
	result, err := s.deps.MoldReceiver.Receive(sample)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	state, _ := s.deps.MoldState.Snapshot(sample.Strand)
	decision := s.deps.MoldControl.Observe(sample)
	setpoint, _ := s.deps.Withdrawal.Current(sample.Strand)
	interlockDecision := s.deps.Interlock.Evaluate([]model.DeviceFact{
		{Device: "mold_level", SequenceID: sample.SequenceID, Heat: sample.Heat, Strand: sample.Strand, Epoch: state.Revision, Healthy: true, Value: sample.LevelMM, ObservedAt: sample.ObservedAt},
		{Device: "withdrawal", SequenceID: sample.SequenceID, Heat: sample.Heat, Strand: sample.Strand, Epoch: setpoint.Epoch, Healthy: true, Value: setpoint.Speed, ObservedAt: sample.ObservedAt},
	})
	writeJSON(writer, http.StatusAccepted, map[string]any{"window": result, "state": state, "control": decision, "interlock": interlockDecision})
}

func (s *Server) listMold(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"windows": s.deps.MoldReceiver.Windows(), "states": s.deps.MoldState.All()})
}

func (s *Server) getMold(writer http.ResponseWriter, request *http.Request) {
	strand, err := model.NormalizeStrand(chi.URLParam(request, "strandID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	window, windowOK := s.deps.MoldReceiver.Window(strand)
	state, stateOK := s.deps.MoldState.Snapshot(strand)
	decision, decisionOK := s.deps.MoldControl.Decision(strand)
	writeJSON(writer, http.StatusOK, map[string]any{"window": window, "window_present": windowOK, "state": state, "state_present": stateOK, "decision": decision, "decision_present": decisionOK})
}
