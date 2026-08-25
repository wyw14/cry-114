package sequence

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type Slab struct {
	SequenceID  model.SequenceID         `json:"sequence_id"`
	Strand      model.StrandID           `json:"strand"`
	Range       model.SlabRange          `json:"range"`
	Revision    model.Revision           `json:"revision"`
	Disposition model.QualityDisposition `json:"disposition"`
	UpdatedAt   time.Time                `json:"updated_at"`
}

type Slabs struct {
	mu     sync.Mutex
	clock  model.Clock
	values map[string]Slab
}

func NewSlabs(clock model.Clock) (*Slabs, error) {
	if clock == nil {
		return nil, errors.New("slab clock is required")
	}
	return &Slabs{clock: clock, values: map[string]Slab{}}, nil
}

func slabKey(sequenceID model.SequenceID, strand model.StrandID, slabRange model.SlabRange) string {
	return sequenceID.String() + ":" + strand.String() + ":" + slabRange.Key()
}

func (s *Slabs) Apply(result model.QualityResult) (Slab, bool, error) {
	if err := result.Validate(); err != nil {
		return Slab{}, false, err
	}
	key := slabKey(result.SequenceID, result.Strand, result.Range)
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.values[key]
	if exists && current.Revision >= result.Revision {
		return current, false, nil
	}
	next := Slab{SequenceID: result.SequenceID, Strand: result.Strand, Range: result.Range, Revision: result.Revision, Disposition: result.Disposition, UpdatedAt: s.clock.Now()}
	s.values[key] = next
	return next, true, nil
}

func (s *Slabs) Get(sequenceID model.SequenceID, strand model.StrandID, slabRange model.SlabRange) (Slab, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.values[slabKey(sequenceID, strand, slabRange)]
	return value, ok
}

func (s *Slabs) List() []Slab {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]Slab, 0, len(s.values))
	for _, slab := range s.values {
		result = append(result, slab)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Range.StartMeter < result[j].Range.StartMeter })
	return result
}
