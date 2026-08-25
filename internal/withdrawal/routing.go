package withdrawal

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type RouteDecision struct {
	SequenceID  model.SequenceID         `json:"sequence_id"`
	Strand      model.StrandID           `json:"strand"`
	Range       model.SlabRange          `json:"range"`
	Revision    model.Revision           `json:"revision"`
	Route       string                   `json:"route"`
	Disposition model.QualityDisposition `json:"disposition"`
	UpdatedAt   time.Time                `json:"updated_at"`
}

type Routing struct {
	mu     sync.Mutex
	clock  model.Clock
	bySlab map[string]RouteDecision
}

func NewRouting(clock model.Clock) (*Routing, error) {
	if clock == nil {
		return nil, errors.New("routing clock is required")
	}
	return &Routing{clock: clock, bySlab: map[string]RouteDecision{}}, nil
}

func routingKey(sequenceID model.SequenceID, strand model.StrandID, slabRange model.SlabRange) string {
	return sequenceID.String() + ":" + strand.String() + ":" + slabRange.Key()
}

func (r *Routing) Apply(sequenceID model.SequenceID, strand model.StrandID, decision model.SlabDecision) (RouteDecision, error) {
	if !sequenceID.Valid() || strand == "" || decision.Revision < 1 {
		return RouteDecision{}, errors.New("route decision identity is invalid")
	}
	if err := decision.Range.Validate(); err != nil {
		return RouteDecision{}, err
	}
	key := routingKey(sequenceID, strand, decision.Range)
	r.mu.Lock()
	defer r.mu.Unlock()
	current, exists := r.bySlab[key]
	if exists && current.Revision >= decision.Revision {
		return current, nil
	}
	next := RouteDecision{
		SequenceID: sequenceID, Strand: strand, Range: decision.Range,
		Revision: decision.Revision, Route: model.RouteForDisposition(decision.Disposition),
		Disposition: decision.Disposition, UpdatedAt: r.clock.Now(),
	}
	r.bySlab[key] = next
	return next, nil
}

func (r *Routing) Get(sequenceID model.SequenceID, strand model.StrandID, slabRange model.SlabRange) (RouteDecision, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.bySlab[routingKey(sequenceID, strand, slabRange)]
	return value, ok
}

func (r *Routing) List() []RouteDecision {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]RouteDecision, 0, len(r.bySlab))
	for _, decision := range r.bySlab {
		result = append(result, decision)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Strand != result[j].Strand {
			return result[i].Strand < result[j].Strand
		}
		return result[i].Range.StartMeter < result[j].Range.StartMeter
	})
	return result
}
