package oscillation

import (
	"errors"
	"math"
	"sync"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type Sample struct {
	Strand     model.StrandID `json:"strand"`
	Frequency  float64        `json:"frequency"`
	StrokeMM   float64        `json:"stroke_mm"`
	ObservedAt time.Time      `json:"observed_at"`
}

type Window struct {
	mu       sync.Mutex
	capacity int
	values   map[model.StrandID][]Sample
}

func NewWindow(capacity int) (*Window, error) {
	if capacity < 2 {
		return nil, errors.New("oscillation window capacity must be at least two")
	}
	return &Window{capacity: capacity, values: map[model.StrandID][]Sample{}}, nil
}

func (w *Window) Add(sample Sample) error {
	if sample.Strand == "" || sample.Frequency <= 0 || sample.StrokeMM <= 0 {
		return errors.New("oscillation sample is invalid")
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	values := append(w.values[sample.Strand], sample)
	if len(values) > w.capacity {
		values = append([]Sample(nil), values[len(values)-w.capacity:]...)
	}
	w.values[sample.Strand] = values
	return nil
}

func (w *Window) Variation(strand model.StrandID) float64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	values := w.values[strand]
	if len(values) < 2 {
		return 0
	}
	minimum := values[0].Frequency
	maximum := minimum
	for _, sample := range values[1:] {
		minimum = math.Min(minimum, sample.Frequency)
		maximum = math.Max(maximum, sample.Frequency)
	}
	return maximum - minimum
}

func (w *Window) Samples(strand model.StrandID) []Sample {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]Sample(nil), w.values[strand]...)
}
