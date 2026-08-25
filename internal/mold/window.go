package mold

import (
	"errors"
	"math"
	"sort"
	"sync"

	"github.com/wyw14/cry-114/internal/model"
)

type Window struct {
	Heat     model.HeatNumber   `json:"heat"`
	Strand   model.StrandID     `json:"strand"`
	Capacity int                `json:"capacity"`
	Samples  []model.MoldSample `json:"samples"`
}

func (w Window) Stable(maxSpread float64) bool {
	if len(w.Samples) < w.Capacity {
		return false
	}
	minimum := w.Samples[0].LevelMM
	maximum := minimum
	for _, sample := range w.Samples[1:] {
		minimum = math.Min(minimum, sample.LevelMM)
		maximum = math.Max(maximum, sample.LevelMM)
	}
	return maximum-minimum <= maxSpread
}

func (w Window) Spread() float64 {
	if len(w.Samples) == 0 {
		return 0
	}
	minimum := w.Samples[0].LevelMM
	maximum := minimum
	for _, sample := range w.Samples[1:] {
		minimum = math.Min(minimum, sample.LevelMM)
		maximum = math.Max(maximum, sample.LevelMM)
	}
	return maximum - minimum
}

type Windows struct {
	mu       sync.RWMutex
	capacity int
	byStrand map[model.StrandID]Window
}

func NewWindows(capacity int) (*Windows, error) {
	if capacity < 2 {
		return nil, errors.New("mold window capacity must be at least two")
	}
	return &Windows{capacity: capacity, byStrand: map[model.StrandID]Window{}}, nil
}

func (w *Windows) Add(sample model.MoldSample) (Window, error) {
	if err := sample.Validate(); err != nil {
		return Window{}, err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	current := w.byStrand[sample.Strand]
	if current.Heat != sample.Heat {
		// A new heat must establish its control state from its own valid samples.
		// Carrying over the previous heat's samples (e.g. tail-pour level swings)
		// would let a freshly stabilized heat inherit a stale spread and trip the
		// unstable-level guard, so the window is rebuilt empty before the new sample.
		current = Window{Heat: sample.Heat, Strand: sample.Strand, Capacity: w.capacity}
	}
	current.Samples = append(current.Samples, sample)
	if len(current.Samples) > w.capacity {
		current.Samples = append([]model.MoldSample(nil), current.Samples[len(current.Samples)-w.capacity:]...)
	}
	w.byStrand[sample.Strand] = current
	return cloneWindow(current), nil
}

func (w *Windows) ResetHeat(strand model.StrandID, heat model.HeatNumber) Window {
	w.mu.Lock()
	defer w.mu.Unlock()
	window := Window{Heat: heat, Strand: strand, Capacity: w.capacity}
	w.byStrand[strand] = window
	return window
}

func (w *Windows) Get(strand model.StrandID) (Window, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	window, ok := w.byStrand[strand]
	return cloneWindow(window), ok
}

func (w *Windows) List() []Window {
	w.mu.RLock()
	defer w.mu.RUnlock()
	result := make([]Window, 0, len(w.byStrand))
	for _, window := range w.byStrand {
		result = append(result, cloneWindow(window))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Strand < result[j].Strand })
	return result
}

func cloneWindow(window Window) Window {
	window.Samples = append([]model.MoldSample(nil), window.Samples...)
	return window
}
