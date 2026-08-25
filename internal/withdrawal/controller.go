package withdrawal

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-114/internal/model"
)

type LevelSnapshot func(model.StrandID) (float64, bool)

type Controller struct {
	mu            sync.Mutex
	setpoints     *Setpoints
	levelSnapshot LevelSnapshot
	suspended     map[model.StrandID]string
}

func NewController(setpoints *Setpoints) (*Controller, error) {
	if setpoints == nil {
		return nil, errors.New("withdrawal setpoints are required")
	}
	return &Controller{setpoints: setpoints, suspended: map[model.StrandID]string{}}, nil
}

func (c *Controller) SetLevelSnapshot(snapshot LevelSnapshot) error {
	if snapshot == nil {
		return errors.New("level snapshot callback is required")
	}
	c.mu.Lock()
	c.levelSnapshot = snapshot
	c.mu.Unlock()
	return nil
}

func (c *Controller) ProtectLowLevel(strand model.StrandID, level float64) (float64, error) {
	c.mu.Lock()
	_, blocked := c.suspended[strand]
	c.mu.Unlock()
	if blocked {
		return 0, errors.New("automatic controller is suspended")
	}
	current, ok := c.setpoints.Current(strand)
	target := 0.6
	if ok && current.Speed > 0 {
		target = current.Speed * 0.8
		if target < 0.2 {
			target = 0.2
		}
	}
	_, err := c.setpoints.Apply(strand, target, "mold_low_level")
	return target, err
}

func (c *Controller) AutomaticAvailable(strand model.StrandID) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, suspended := c.suspended[strand]
	return !suspended
}

func (c *Controller) Suspend(strand model.StrandID, owner string) error {
	if strand == "" || owner == "" {
		return errors.New("suspension identity is incomplete")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if active, ok := c.suspended[strand]; ok && active != owner {
		return errors.New("automatic controller is owned by another operation")
	}
	c.suspended[strand] = owner
	return nil
}

func (c *Controller) Resume(strand model.StrandID, owner string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	active, ok := c.suspended[strand]
	if !ok || active != owner {
		return false
	}
	delete(c.suspended, strand)
	return true
}

func (c *Controller) SpeedSnapshot(strand model.StrandID) (Setpoint, float64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	snapshot := c.levelSnapshot
	level := 0.0
	hasLevel := false
	if snapshot != nil {
		level, hasLevel = snapshot(strand)
	}
	setpoint, ok := c.setpoints.Current(strand)
	return setpoint, level, ok && hasLevel
}

func (c *Controller) ApplyAutomatic(strand model.StrandID, speed float64, source string) (Setpoint, error) {
	if !c.AutomaticAvailable(strand) {
		return Setpoint{}, errors.New("automatic controller is suspended")
	}
	return c.setpoints.Apply(strand, speed, source)
}

func (c *Controller) Current(strand model.StrandID) (Setpoint, bool) {
	return c.setpoints.Current(strand)
}
