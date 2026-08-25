package sequence

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-114/internal/cooling"
	"github.com/wyw14/cry-114/internal/model"
)

type StrandStop struct {
	coordinator *Coordinator
	header      *cooling.Header
}

func NewStrandStop(coordinator *Coordinator, header *cooling.Header) (*StrandStop, error) {
	if coordinator == nil || header == nil {
		return nil, errors.New("strand stop dependencies are required")
	}
	return &StrandStop{coordinator: coordinator, header: header}, nil
}

func (s *StrandStop) Stop(sequenceID model.SequenceID, strandID model.StrandID, emergency bool) (model.Sequence, error) {
	sequence, ok := s.coordinator.Get(sequenceID)
	if !ok {
		return model.Sequence{}, fmt.Errorf("sequence %s not found", sequenceID)
	}
	strand, ok := sequence.Strands[strandID]
	if !ok {
		return model.Sequence{}, fmt.Errorf("strand %s not found", strandID)
	}
	if emergency {
		strand.State = model.StrandEmergency
	} else {
		strand.State = model.StrandStopped
	}
	// A strand stop only owns its own cooling share on the shared header.
	// Releasing by sequence ID would drop every parallel strand that rides
	// the same header (and shares the sequence), starving the strands still
	// casting and tripping overheat alarms. Release only this strand's share.
	s.header.ReleaseStrand(strandID)
	return s.coordinator.UpdateStrand(sequenceID, strand)
}

func (s *StrandStop) CoolingShare(strand model.StrandID) (cooling.HeaderShare, bool) {
	return s.header.Share(strand)
}

func (s *StrandStop) ActiveShares() []cooling.HeaderShare {
	return s.header.Shares()
}
