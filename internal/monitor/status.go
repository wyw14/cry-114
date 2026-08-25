package monitor

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type ComponentStatus struct {
	Name      string    `json:"name"`
	Healthy   bool      `json:"healthy"`
	Message   string    `json:"message"`
	CheckedAt time.Time `json:"checked_at"`
}

type Status struct {
	mu         sync.Mutex
	clock      model.Clock
	startedAt  time.Time
	components map[string]ComponentStatus
}

func NewStatus(clock model.Clock) (*Status, error) {
	if clock == nil {
		return nil, errors.New("monitor clock is required")
	}
	now := clock.Now()
	return &Status{clock: clock, startedAt: now, components: map[string]ComponentStatus{}}, nil
}

func (s *Status) Set(name string, healthy bool, message string) error {
	if name == "" {
		return errors.New("component name is required")
	}
	s.mu.Lock()
	s.components[name] = ComponentStatus{Name: name, Healthy: healthy, Message: message, CheckedAt: s.clock.Now()}
	s.mu.Unlock()
	return nil
}

func (s *Status) Snapshot() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	components := make([]ComponentStatus, 0, len(s.components))
	healthy := true
	for _, component := range s.components {
		components = append(components, component)
		if !component.Healthy {
			healthy = false
		}
	}
	return map[string]any{
		"service":        "castflow",
		"healthy":        healthy,
		"started_at":     s.startedAt,
		"uptime_seconds": s.clock.Now().Sub(s.startedAt).Seconds(),
		"components":     components,
	}
}

func (s *Status) Healthy() bool {
	snapshot := s.Snapshot()
	value, _ := snapshot["healthy"].(bool)
	return value
}

func (s *Status) StartedAt() time.Time {
	return s.startedAt
}
