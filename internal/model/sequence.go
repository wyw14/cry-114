package model

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

type SequenceState string

const (
	SequencePreparing   SequenceState = "preparing"
	SequenceLadleOpen   SequenceState = "ladle_open"
	SequenceCasting     SequenceState = "casting"
	SequenceLadleChange SequenceState = "ladle_change"
	SequenceTailing     SequenceState = "tailing"
	SequenceCompleted   SequenceState = "completed"
	SequenceBreakout    SequenceState = "breakout_stopped"
	SequenceForcedStop  SequenceState = "forced_stopped"
)

type StrandState string

const (
	StrandPreparing StrandState = "preparing"
	StrandCasting   StrandState = "casting"
	StrandTailing   StrandState = "tailing"
	StrandStopped   StrandState = "stopped"
	StrandEmergency StrandState = "emergency_stopped"
)

type Strand struct {
	ID             StrandID    `json:"id"`
	State          StrandState `json:"state"`
	SpeedMPerMin   float64     `json:"speed_m_per_min"`
	MoldLevelMM    float64     `json:"mold_level_mm"`
	CoolingFlowLPM float64     `json:"cooling_flow_lpm"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

type Sequence struct {
	ID        SequenceID          `json:"id"`
	Heat      HeatNumber          `json:"heat"`
	State     SequenceState       `json:"state"`
	Revision  Revision            `json:"revision"`
	StartedAt time.Time           `json:"started_at"`
	UpdatedAt time.Time           `json:"updated_at"`
	Strands   map[StrandID]Strand `json:"strands"`
	Tags      map[string]string   `json:"tags"`
	History   []SequenceState     `json:"history"`
}

func NewSequence(heat HeatNumber, strands []StrandID, now time.Time) (*Sequence, error) {
	if heat == "" {
		return nil, errors.New("heat number is required")
	}
	if len(strands) == 0 {
		return nil, errors.New("at least one strand is required")
	}
	sequence := &Sequence{
		ID:        NewSequenceID(),
		Heat:      heat,
		State:     SequencePreparing,
		Revision:  1,
		StartedAt: now.UTC(),
		UpdatedAt: now.UTC(),
		Strands:   make(map[StrandID]Strand, len(strands)),
		Tags:      map[string]string{},
		History:   []SequenceState{SequencePreparing},
	}
	for _, id := range strands {
		if id == "" {
			return nil, errors.New("strand id is required")
		}
		if _, exists := sequence.Strands[id]; exists {
			return nil, fmt.Errorf("duplicate strand %s", id)
		}
		sequence.Strands[id] = Strand{ID: id, State: StrandPreparing, UpdatedAt: now.UTC()}
	}
	return sequence, nil
}

func (s *Sequence) Transition(next SequenceState, now time.Time) error {
	if !AllowedSequenceTransition(s.State, next) {
		return fmt.Errorf("sequence transition %s to %s is not allowed", s.State, next)
	}
	s.State = next
	s.Revision++
	s.UpdatedAt = now.UTC()
	s.History = append(s.History, next)
	return nil
}

func AllowedSequenceTransition(current, next SequenceState) bool {
	if current == next {
		return true
	}
	if next == SequenceBreakout || next == SequenceForcedStop {
		return current != SequenceCompleted && current != SequenceBreakout && current != SequenceForcedStop
	}
	switch current {
	case SequencePreparing:
		return next == SequenceLadleOpen
	case SequenceLadleOpen:
		return next == SequenceCasting
	case SequenceCasting:
		return next == SequenceLadleChange || next == SequenceTailing
	case SequenceLadleChange:
		return next == SequenceCasting || next == SequenceTailing
	case SequenceTailing:
		return next == SequenceCompleted
	default:
		return false
	}
}

func (s *Sequence) SetStrand(strand Strand) error {
	if _, ok := s.Strands[strand.ID]; !ok {
		return fmt.Errorf("strand %s is not part of sequence", strand.ID)
	}
	s.Strands[strand.ID] = strand
	return nil
}

func (s *Sequence) ActiveStrands() []StrandID {
	ids := make([]StrandID, 0, len(s.Strands))
	for id, strand := range s.Strands {
		if strand.State != StrandStopped && strand.State != StrandEmergency {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func (s *Sequence) Clone() Sequence {
	copyValue := *s
	copyValue.Strands = make(map[StrandID]Strand, len(s.Strands))
	for key, value := range s.Strands {
		copyValue.Strands[key] = value
	}
	copyValue.Tags = make(map[string]string, len(s.Tags))
	for key, value := range s.Tags {
		copyValue.Tags[key] = value
	}
	copyValue.History = append([]SequenceState(nil), s.History...)
	return copyValue
}

func (s *Sequence) Terminal() bool {
	return s.State == SequenceCompleted || s.State == SequenceBreakout || s.State == SequenceForcedStop
}
