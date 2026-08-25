package sequence

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type TailoutSnapshot = model.TailoutState

type Tailouts struct {
	mu     sync.Mutex
	clock  model.Clock
	states map[model.SequenceID]TailoutSnapshot
}

func NewTailouts(clock model.Clock) (*Tailouts, error) {
	if clock == nil {
		return nil, errors.New("tailout clock is required")
	}
	return &Tailouts{clock: clock, states: map[model.SequenceID]TailoutSnapshot{}}, nil
}

func (t *Tailouts) Start(sequenceID model.SequenceID, duration time.Duration) (TailoutSnapshot, error) {
	if !sequenceID.Valid() || duration <= 0 {
		return TailoutSnapshot{}, errors.New("tailout request is invalid")
	}
	now := t.clock.Now()
	state := TailoutSnapshot{SequenceID: sequenceID, StartedAt: now, Deadline: now.Add(duration), Duration: duration, Active: true}
	t.mu.Lock()
	t.states[sequenceID] = state
	t.mu.Unlock()
	return state, nil
}

func (t *Tailouts) Restore(snapshot TailoutSnapshot) (TailoutSnapshot, error) {
	if !snapshot.SequenceID.Valid() || snapshot.Duration <= 0 {
		return TailoutSnapshot{}, errors.New("tailout snapshot is invalid")
	}
	snapshot.StartedAt = t.clock.Now()
	snapshot.Deadline = snapshot.StartedAt.Add(snapshot.Duration)
	if snapshot.Active && !t.clock.Now().Before(snapshot.Deadline) {
		snapshot.Active = false
	}
	t.mu.Lock()
	t.states[snapshot.SequenceID] = snapshot
	t.mu.Unlock()
	return snapshot, nil
}

func (t *Tailouts) Remaining(sequenceID model.SequenceID) time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	state, ok := t.states[sequenceID]
	if !ok || !state.Active || !t.clock.Now().Before(state.Deadline) {
		return 0
	}
	return state.Deadline.Sub(t.clock.Now())
}

func (t *Tailouts) Snapshot(sequenceID model.SequenceID) (TailoutSnapshot, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	state, ok := t.states[sequenceID]
	return state, ok
}

func (t *Tailouts) Complete(sequenceID model.SequenceID) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	state, ok := t.states[sequenceID]
	if !ok {
		return false
	}
	state.Active = false
	t.states[sequenceID] = state
	return true
}

func (t *Tailouts) List() []model.TailoutState {
	t.mu.Lock()
	defer t.mu.Unlock()
	result := make([]model.TailoutState, 0, len(t.states))
	for _, state := range t.states {
		result = append(result, state)
	}
	return result
}
