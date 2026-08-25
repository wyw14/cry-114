package sequence

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-114/internal/journal"
	"github.com/wyw14/cry-114/internal/model"
)

type Coordinator struct {
	mu        sync.RWMutex
	clock     model.Clock
	journal   *journal.Store
	sequences map[model.SequenceID]*model.Sequence
}

func NewCoordinator(clock model.Clock, store *journal.Store) (*Coordinator, error) {
	if clock == nil || store == nil {
		return nil, errors.New("sequence coordinator dependencies are required")
	}
	return &Coordinator{clock: clock, journal: store, sequences: map[model.SequenceID]*model.Sequence{}}, nil
}

func (c *Coordinator) Create(heat model.HeatNumber, strands []model.StrandID) (model.Sequence, error) {
	sequence, err := model.NewSequence(heat, strands, c.clock.Now())
	if err != nil {
		return model.Sequence{}, err
	}
	event, err := journal.NewEvent(sequence.ID, "", "sequence_created", sequence.Revision, sequence.Clone(), c.clock.Now())
	if err != nil {
		return model.Sequence{}, err
	}
	if _, err := c.journal.Append(event); err != nil {
		return model.Sequence{}, err
	}
	c.mu.Lock()
	c.sequences[sequence.ID] = sequence
	c.mu.Unlock()
	return sequence.Clone(), nil
}

func (c *Coordinator) Get(id model.SequenceID) (model.Sequence, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	sequence, ok := c.sequences[id]
	if !ok {
		return model.Sequence{}, false
	}
	return sequence.Clone(), true
}

func (c *Coordinator) List() []model.Sequence {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]model.Sequence, 0, len(c.sequences))
	for _, sequence := range c.sequences {
		result = append(result, sequence.Clone())
	}
	sort.Slice(result, func(i, j int) bool { return result[i].StartedAt.Before(result[j].StartedAt) })
	return result
}

func (c *Coordinator) Transition(id model.SequenceID, next model.SequenceState) (model.Sequence, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	sequence, ok := c.sequences[id]
	if !ok {
		return model.Sequence{}, fmt.Errorf("sequence %s not found", id)
	}
	if err := sequence.Transition(next, c.clock.Now()); err != nil {
		return model.Sequence{}, err
	}
	event, err := journal.NewEvent(sequence.ID, "", "sequence_transition", sequence.Revision, map[string]any{"state": next}, c.clock.Now())
	if err != nil {
		return model.Sequence{}, err
	}
	if _, err := c.journal.Append(event); err != nil {
		return model.Sequence{}, err
	}
	return sequence.Clone(), nil
}

func (c *Coordinator) UpdateStrand(id model.SequenceID, strand model.Strand) (model.Sequence, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	sequence, ok := c.sequences[id]
	if !ok {
		return model.Sequence{}, fmt.Errorf("sequence %s not found", id)
	}
	strand.UpdatedAt = c.clock.Now()
	if err := sequence.SetStrand(strand); err != nil {
		return model.Sequence{}, err
	}
	sequence.Revision++
	sequence.UpdatedAt = c.clock.Now()
	event, err := journal.NewEvent(sequence.ID, strand.ID, "strand_updated", sequence.Revision, strand, c.clock.Now())
	if err != nil {
		return model.Sequence{}, err
	}
	if _, err := c.journal.Append(event); err != nil {
		return model.Sequence{}, err
	}
	return sequence.Clone(), nil
}

func (c *Coordinator) Restore(sequences map[model.SequenceID]model.Sequence) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, value := range sequences {
		copyValue := value.Clone()
		c.sequences[id] = &copyValue
	}
}

func (c *Coordinator) JournalOffset() int64 {
	return c.journal.LastOffset()
}

func (c *Coordinator) Now() time.Time {
	return c.clock.Now()
}
