package withdrawal

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type EmergencyStop struct {
	EventID   string         `json:"event_id"`
	Strand    model.StrandID `json:"strand"`
	Setpoint  Setpoint       `json:"setpoint"`
	StoppedAt time.Time      `json:"stopped_at"`
}

type Emergency struct {
	mu        sync.Mutex
	clock     model.Clock
	setpoints *Setpoints
	stops     map[model.StrandID]EmergencyStop
}

func NewEmergency(clock model.Clock, setpoints *Setpoints) (*Emergency, error) {
	if clock == nil || setpoints == nil {
		return nil, errors.New("emergency stop dependencies are required")
	}
	return &Emergency{clock: clock, setpoints: setpoints, stops: map[model.StrandID]EmergencyStop{}}, nil
}

func (e *Emergency) Stop(event model.BreakoutEvent) (EmergencyStop, error) {
	if err := event.Validate(); err != nil {
		return EmergencyStop{}, err
	}
	setpoint, err := e.setpoints.Stop(event.Strand, "breakout:"+event.ID)
	if err != nil {
		return EmergencyStop{}, err
	}
	stop := EmergencyStop{EventID: event.ID, Strand: event.Strand, Setpoint: setpoint, StoppedAt: e.clock.Now()}
	e.mu.Lock()
	e.stops[event.Strand] = stop
	e.mu.Unlock()
	return stop, nil
}

func (e *Emergency) IsStopped(strand model.StrandID) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	_, ok := e.stops[strand]
	return ok
}

func (e *Emergency) Stops() []EmergencyStop {
	e.mu.Lock()
	defer e.mu.Unlock()
	result := make([]EmergencyStop, 0, len(e.stops))
	for _, stop := range e.stops {
		result = append(result, stop)
	}
	return result
}
