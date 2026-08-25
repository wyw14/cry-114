package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-114/internal/model"
)

type createSequenceRequest struct {
	Heat    string   `json:"heat"`
	Strands []string `json:"strands"`
}

func (s *Server) listSequences(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"sequences": s.deps.Sequences.List(), "journal_offset": s.deps.Sequences.JournalOffset()})
}

func (s *Server) createSequence(writer http.ResponseWriter, request *http.Request) {
	var input createSequenceRequest
	if err := readJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	heat, err := model.NormalizeHeat(input.Heat)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	strands := make([]model.StrandID, 0, len(input.Strands))
	for _, value := range input.Strands {
		strand, err := model.NormalizeStrand(value)
		if err != nil {
			writeError(writer, http.StatusBadRequest, err)
			return
		}
		strands = append(strands, strand)
	}
	sequence, err := s.deps.Sequences.Create(heat, strands)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	for _, strand := range strands {
		_, _ = s.deps.CoolingHeader.Reserve(sequence.ID, strand, 600)
		_, _ = s.deps.Withdrawal.ApplyAutomatic(strand, 1.0, "sequence_start")
	}
	writeJSON(writer, http.StatusCreated, sequence)
}

func (s *Server) transitionSequence(writer http.ResponseWriter, request *http.Request) {
	sequenceID := model.SequenceID(chi.URLParam(request, "sequenceID"))
	var input struct {
		State model.SequenceState `json:"state"`
	}
	if err := readJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	sequence, err := s.deps.Sequences.Transition(sequenceID, input.State)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, sequence)
}

func (s *Server) changeHeat(writer http.ResponseWriter, request *http.Request) {
	sequenceID := model.SequenceID(chi.URLParam(request, "sequenceID"))
	var input struct {
		Heat string `json:"heat"`
	}
	if err := readJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	heat, err := model.NormalizeHeat(input.Heat)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	sequence, err := s.deps.HeatChange.Apply(sequenceID, heat)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, sequence)
}

func requireSequenceID(value string) (model.SequenceID, error) {
	id := model.SequenceID(value)
	if !id.Valid() {
		return "", errors.New("sequence id is invalid")
	}
	return id, nil
}
