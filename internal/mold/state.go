package mold

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-114/internal/model"
)

type LevelState struct {
	Strand   model.StrandID `json:"strand"`
	LevelMM  float64        `json:"level_mm"`
	Low      bool           `json:"low"`
	Revision int64          `json:"revision"`
}

type State struct {
	mu        sync.Mutex
	lowLevel  float64
	levels    map[model.StrandID]LevelState
	callbacks []func(LevelState)
}

func NewState(lowLevel float64) (*State, error) {
	if lowLevel <= 0 {
		return nil, errors.New("low level threshold must be positive")
	}
	return &State{lowLevel: lowLevel, levels: map[model.StrandID]LevelState{}}, nil
}

func (s *State) Subscribe(callback func(LevelState)) error {
	if callback == nil {
		return errors.New("level callback is required")
	}
	s.mu.Lock()
	s.callbacks = append(s.callbacks, callback)
	s.mu.Unlock()
	return nil
}

func (s *State) Update(strand model.StrandID, level float64) LevelState {
	s.mu.Lock()
	current := s.levels[strand]
	next := LevelState{Strand: strand, LevelMM: level, Low: level < s.lowLevel, Revision: current.Revision + 1}
	s.levels[strand] = next
	callbacks := append([]func(LevelState){}, s.callbacks...)
	changedToLow := !current.Low && next.Low
	s.mu.Unlock()
	if changedToLow {
		for _, callback := range callbacks {
			callback(next)
		}
	}
	return next
}

func (s *State) Snapshot(strand model.StrandID) (LevelState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.levels[strand]
	return state, ok
}

func (s *State) All() []LevelState {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]LevelState, 0, len(s.levels))
	for _, state := range s.levels {
		result = append(result, state)
	}
	return result
}

func (s *State) Threshold() float64 {
	return s.lowLevel
}
