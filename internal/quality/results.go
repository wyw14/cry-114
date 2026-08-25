package quality

import (
	"errors"
	"fmt"
	"sort"
	"sync"

	"github.com/wyw14/cry-114/internal/model"
)

type Key struct {
	SequenceID model.SequenceID
	Strand     model.StrandID
	RangeKey   string
}

type Results struct {
	mu        sync.Mutex
	values    map[Key]model.QualityResult
	listeners []func(model.QualityResult)
}

func NewResults() *Results {
	return &Results{values: map[Key]model.QualityResult{}}
}

func resultKey(result model.QualityResult) Key {
	return Key{SequenceID: result.SequenceID, Strand: result.Strand, RangeKey: result.Range.Key()}
}

func (r *Results) Subscribe(listener func(model.QualityResult)) error {
	if listener == nil {
		return errors.New("quality listener is required")
	}
	r.mu.Lock()
	r.listeners = append(r.listeners, listener)
	r.mu.Unlock()
	return nil
}

func (r *Results) Apply(result model.QualityResult) (bool, error) {
	if err := result.Validate(); err != nil {
		return false, err
	}
	key := resultKey(result)
	r.mu.Lock()
	current, exists := r.values[key]
	if exists && current.Revision >= result.Revision {
		r.mu.Unlock()
		return false, nil
	}
	r.values[key] = result
	listeners := append([]func(model.QualityResult){}, r.listeners...)
	r.mu.Unlock()
	if !exists {
		for _, listener := range listeners {
			listener(result)
		}
	}
	return true, nil
}

func (r *Results) Get(sequenceID model.SequenceID, strand model.StrandID, slabRange model.SlabRange) (model.QualityResult, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.values[Key{SequenceID: sequenceID, Strand: strand, RangeKey: slabRange.Key()}]
	return value, ok
}

func (r *Results) Require(sequenceID model.SequenceID, strand model.StrandID, slabRange model.SlabRange) (model.QualityResult, error) {
	value, ok := r.Get(sequenceID, strand, slabRange)
	if !ok {
		return model.QualityResult{}, fmt.Errorf("quality result not found for %s", slabRange.Key())
	}
	return value, nil
}

func (r *Results) List() []model.QualityResult {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]model.QualityResult, 0, len(r.values))
	for _, value := range r.values {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Strand != result[j].Strand {
			return result[i].Strand < result[j].Strand
		}
		return result[i].Range.StartMeter < result[j].Range.StartMeter
	})
	return result
}

func (r *Results) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.values)
}
