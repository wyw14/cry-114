package oscillation

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type Setpoint struct {
	Strand    model.StrandID `json:"strand"`
	Frequency float64        `json:"frequency"`
	StrokeMM  float64        `json:"stroke_mm"`
	Epoch     int64          `json:"epoch"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type Controller struct {
	mu      sync.Mutex
	clock   model.Clock
	window  *Window
	current map[model.StrandID]Setpoint
}

func NewController(clock model.Clock, window *Window) (*Controller, error) {
	if clock == nil || window == nil {
		return nil, errors.New("oscillation controller dependencies are required")
	}
	return &Controller{clock: clock, window: window, current: map[model.StrandID]Setpoint{}}, nil
}

func (c *Controller) Apply(strand model.StrandID, frequency, stroke float64) (Setpoint, error) {
	if strand == "" || frequency <= 0 || stroke <= 0 {
		return Setpoint{}, errors.New("oscillation setpoint is invalid")
	}
	c.mu.Lock()
	current := c.current[strand]
	next := Setpoint{Strand: strand, Frequency: frequency, StrokeMM: stroke, Epoch: current.Epoch + 1, UpdatedAt: c.clock.Now()}
	c.current[strand] = next
	c.mu.Unlock()
	if err := c.window.Add(Sample{Strand: strand, Frequency: frequency, StrokeMM: stroke, ObservedAt: next.UpdatedAt}); err != nil {
		return Setpoint{}, err
	}
	return next, nil
}

func (c *Controller) Current(strand model.StrandID) (Setpoint, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	value, ok := c.current[strand]
	return value, ok
}

func (c *Controller) Variation(strand model.StrandID) float64 {
	return c.window.Variation(strand)
}

func (c *Controller) Samples(strand model.StrandID) []Sample {
	return c.window.Samples(strand)
}
