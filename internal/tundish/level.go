package tundish

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type LevelSample struct {
	SequenceID model.SequenceID `json:"sequence_id"`
	Heat       model.HeatNumber `json:"heat"`
	LevelT     float64          `json:"level_t"`
	ObservedAt time.Time        `json:"observed_at"`
}

type LevelMonitor struct {
	mu      sync.RWMutex
	minimum float64
	maximum float64
	samples map[model.SequenceID][]LevelSample
}

func NewLevelMonitor(minimum, maximum float64) (*LevelMonitor, error) {
	if minimum < 0 || maximum <= minimum {
		return nil, errors.New("invalid tundish level range")
	}
	return &LevelMonitor{minimum: minimum, maximum: maximum, samples: map[model.SequenceID][]LevelSample{}}, nil
}

func (m *LevelMonitor) Record(sample LevelSample) error {
	if !sample.SequenceID.Valid() || sample.Heat == "" {
		return errors.New("level sample identity is incomplete")
	}
	if sample.LevelT < 0 || sample.LevelT > m.maximum*1.5 {
		return errors.New("tundish level is outside sensor range")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	values := append(m.samples[sample.SequenceID], sample)
	if len(values) > 32 {
		values = append([]LevelSample(nil), values[len(values)-32:]...)
	}
	m.samples[sample.SequenceID] = values
	return nil
}

func (m *LevelMonitor) Latest(sequenceID model.SequenceID) (LevelSample, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	values := m.samples[sequenceID]
	if len(values) == 0 {
		return LevelSample{}, false
	}
	return values[len(values)-1], true
}

func (m *LevelMonitor) SafeForChange(sequenceID model.SequenceID) bool {
	value, ok := m.Latest(sequenceID)
	return ok && value.LevelT >= m.minimum && value.LevelT <= m.maximum
}

func (m *LevelMonitor) SequenceIDs() []model.SequenceID {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ids := make([]model.SequenceID, 0, len(m.samples))
	for id := range m.samples {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func (m *LevelMonitor) Range() (float64, float64) {
	return m.minimum, m.maximum
}
