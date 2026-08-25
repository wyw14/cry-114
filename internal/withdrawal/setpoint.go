package withdrawal

import (
	"errors"
	"math"
	"sync"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type Setpoint struct {
	Strand    model.StrandID `json:"strand"`
	Speed     float64        `json:"speed"`
	Source    string         `json:"source"`
	Epoch     int64          `json:"epoch"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type Setpoints struct {
	mu      sync.Mutex
	clock   model.Clock
	minimum float64
	maximum float64
	values  map[model.StrandID]Setpoint
}

func NewSetpoints(clock model.Clock, minimum, maximum float64) (*Setpoints, error) {
	if clock == nil {
		return nil, errors.New("withdrawal clock is required")
	}
	if minimum < 0 || maximum <= minimum {
		return nil, errors.New("withdrawal speed range is invalid")
	}
	return &Setpoints{clock: clock, minimum: minimum, maximum: maximum, values: map[model.StrandID]Setpoint{}}, nil
}

func (s *Setpoints) Apply(strand model.StrandID, speed float64, source string) (Setpoint, error) {
	if strand == "" || source == "" || math.IsNaN(speed) || speed < s.minimum || speed > s.maximum {
		return Setpoint{}, errors.New("withdrawal setpoint is invalid")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current := s.values[strand]
	next := Setpoint{Strand: strand, Speed: speed, Source: source, Epoch: current.Epoch + 1, UpdatedAt: s.clock.Now()}
	s.values[strand] = next
	return next, nil
}

func (s *Setpoints) Current(strand model.StrandID) (Setpoint, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.values[strand]
	return value, ok
}

func (s *Setpoints) Stop(strand model.StrandID, source string) (Setpoint, error) {
	return s.Apply(strand, 0, source)
}

func (s *Setpoints) Range() (float64, float64) {
	return s.minimum, s.maximum
}
