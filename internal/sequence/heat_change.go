package sequence

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-114/internal/model"
)

type HeatChange struct {
	coordinator *Coordinator
	reset       func(model.StrandID, model.HeatNumber)
}

func NewHeatChange(coordinator *Coordinator, reset func(model.StrandID, model.HeatNumber)) (*HeatChange, error) {
	if coordinator == nil || reset == nil {
		return nil, errors.New("heat change dependencies are required")
	}
	return &HeatChange{coordinator: coordinator, reset: reset}, nil
}

func (h *HeatChange) Apply(sequenceID model.SequenceID, heat model.HeatNumber) (model.Sequence, error) {
	if heat == "" {
		return model.Sequence{}, errors.New("new heat is required")
	}
	h.coordinator.mu.Lock()
	defer h.coordinator.mu.Unlock()
	sequence, ok := h.coordinator.sequences[sequenceID]
	if !ok {
		return model.Sequence{}, fmt.Errorf("sequence %s not found", sequenceID)
	}
	if sequence.Terminal() {
		return model.Sequence{}, errors.New("terminal sequence cannot change heat")
	}
	if sequence.Heat == heat {
		return sequence.Clone(), nil
	}
	for strand := range sequence.Strands {
		h.reset(strand, heat)
	}
	sequence.Heat = heat
	sequence.Revision++
	sequence.UpdatedAt = h.coordinator.clock.Now()
	return sequence.Clone(), nil
}
