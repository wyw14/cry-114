package breakout

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-114/internal/model"
)

type Signal struct {
	SequenceID   model.SequenceID `json:"sequence_id"`
	Heat         model.HeatNumber `json:"heat"`
	Strand       model.StrandID   `json:"strand"`
	TemperatureC float64          `json:"temperature_c"`
	LevelDropMM  float64          `json:"level_drop_mm"`
	ObservedAt   time.Time        `json:"observed_at"`
}

type Detector struct {
	mu               sync.Mutex
	clock            model.Clock
	temperatureLimit float64
	levelDropLimit   float64
	events           []model.BreakoutEvent
}

func NewDetector(clock model.Clock, temperatureLimit, levelDropLimit float64) (*Detector, error) {
	if clock == nil || temperatureLimit <= 0 || levelDropLimit <= 0 {
		return nil, errors.New("breakout detector configuration is invalid")
	}
	return &Detector{clock: clock, temperatureLimit: temperatureLimit, levelDropLimit: levelDropLimit}, nil
}

func (d *Detector) Observe(signal Signal) (model.BreakoutEvent, bool, error) {
	if !signal.SequenceID.Valid() || signal.Heat == "" || signal.Strand == "" {
		return model.BreakoutEvent{}, false, errors.New("breakout signal identity is incomplete")
	}
	severity := model.BreakoutWatch
	reason := "signal remains below critical threshold"
	triggered := signal.TemperatureC >= d.temperatureLimit && signal.LevelDropMM >= d.levelDropLimit
	if triggered {
		severity = model.BreakoutCritical
		reason = "mold temperature and level drop exceeded critical limits"
	}
	event := model.BreakoutEvent{ID: uuid.NewString(), SequenceID: signal.SequenceID, Heat: signal.Heat, Strand: signal.Strand, Severity: severity, Reason: reason, DetectedAt: d.clock.Now()}
	if err := event.Validate(); err != nil {
		return model.BreakoutEvent{}, false, err
	}
	d.mu.Lock()
	d.events = append(d.events, event)
	d.mu.Unlock()
	return event, triggered, nil
}

func (d *Detector) Events() []model.BreakoutEvent {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]model.BreakoutEvent(nil), d.events...)
}

func (d *Detector) Limits() (float64, float64) {
	return d.temperatureLimit, d.levelDropLimit
}
