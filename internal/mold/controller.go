package mold

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-114/internal/model"
)

type SpeedProtector interface {
	ProtectLowLevel(model.StrandID, float64) (float64, error)
	AutomaticAvailable(model.StrandID) bool
}

type ControlDecision struct {
	Strand      model.StrandID `json:"strand"`
	LevelMM     float64        `json:"level_mm"`
	Requested   bool           `json:"requested"`
	TargetSpeed float64        `json:"target_speed"`
	Reason      string         `json:"reason"`
}

type Controller struct {
	mu        sync.Mutex
	protector SpeedProtector
	lowLevel  float64
	decisions map[model.StrandID]ControlDecision
	paused    map[model.StrandID]string
}

func NewController(protector SpeedProtector, lowLevel float64) (*Controller, error) {
	if protector == nil {
		return nil, errors.New("mold speed protector is required")
	}
	if lowLevel <= 0 {
		return nil, errors.New("mold low level threshold must be positive")
	}
	return &Controller{protector: protector, lowLevel: lowLevel, decisions: map[model.StrandID]ControlDecision{}, paused: map[model.StrandID]string{}}, nil
}

func (c *Controller) Observe(sample model.MoldSample) ControlDecision {
	decision := ControlDecision{Strand: sample.Strand, LevelMM: sample.LevelMM, Reason: "level within control band"}
	if sample.LevelMM < c.lowLevel {
		decision.Reason = "automatic protection unavailable"
		if c.ProtectionAvailable(sample.Strand) && c.protector.AutomaticAvailable(sample.Strand) {
			target, err := c.protector.ProtectLowLevel(sample.Strand, sample.LevelMM)
			if err == nil {
				decision.Requested = true
				decision.TargetSpeed = target
				decision.Reason = "low level protection requested"
			} else {
				decision.Reason = err.Error()
			}
		}
	}
	c.mu.Lock()
	c.decisions[sample.Strand] = decision
	c.mu.Unlock()
	return decision
}

func (c *Controller) Decision(strand model.StrandID) (ControlDecision, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	decision, ok := c.decisions[strand]
	return decision, ok
}

func (c *Controller) Threshold() float64 {
	return c.lowLevel
}

func (c *Controller) PauseProtection(strand model.StrandID, owner string) error {
	if strand == "" || owner == "" {
		return errors.New("protection pause identity is incomplete")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if active, ok := c.paused[strand]; ok && active != owner {
		return errors.New("mold protection is owned by another operation")
	}
	c.paused[strand] = owner
	return nil
}

func (c *Controller) ResumeProtection(strand model.StrandID, owner string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	active, ok := c.paused[strand]
	if !ok || active != "manual:"+owner {
		return false
	}
	delete(c.paused, strand)
	return true
}

func (c *Controller) ProtectionAvailable(strand model.StrandID) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, paused := c.paused[strand]
	return !paused
}
