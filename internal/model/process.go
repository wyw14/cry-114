package model

import (
	"errors"
	"math"
	"time"
)

type MoldSample struct {
	SequenceID   SequenceID `json:"sequence_id"`
	Heat         HeatNumber `json:"heat"`
	Strand       StrandID   `json:"strand"`
	LevelMM      float64    `json:"level_mm"`
	TemperatureC float64    `json:"temperature_c"`
	ObservedAt   time.Time  `json:"observed_at"`
}

func (s MoldSample) Validate() error {
	if !s.SequenceID.Valid() || s.Heat == "" || s.Strand == "" {
		return errors.New("mold sample identity is incomplete")
	}
	if math.IsNaN(s.LevelMM) || math.IsInf(s.LevelMM, 0) || s.LevelMM < 0 || s.LevelMM > 300 {
		return errors.New("mold level is outside operating range")
	}
	if s.TemperatureC < 500 || s.TemperatureC > 2000 {
		return errors.New("mold temperature is outside operating range")
	}
	return nil
}

type CoolingTarget struct {
	SequenceID SequenceID `json:"sequence_id"`
	Heat       HeatNumber `json:"heat"`
	Strand     StrandID   `json:"strand"`
	Zone       string     `json:"zone"`
	FlowLPM    float64    `json:"flow_lpm"`
	Epoch      int64      `json:"epoch"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (t CoolingTarget) Validate() error {
	if !t.SequenceID.Valid() || t.Heat == "" || t.Strand == "" || t.Zone == "" {
		return errors.New("cooling target identity is incomplete")
	}
	if t.FlowLPM < 0 || t.FlowLPM > 10000 {
		return errors.New("cooling target flow is outside range")
	}
	if t.Epoch < 1 {
		return errors.New("cooling target epoch must be positive")
	}
	return nil
}

type BreakoutSeverity string

const (
	BreakoutWatch    BreakoutSeverity = "watch"
	BreakoutCritical BreakoutSeverity = "critical"
)

type BreakoutEvent struct {
	ID         string           `json:"id"`
	SequenceID SequenceID       `json:"sequence_id"`
	Heat       HeatNumber       `json:"heat"`
	Strand     StrandID         `json:"strand"`
	Severity   BreakoutSeverity `json:"severity"`
	Reason     string           `json:"reason"`
	DetectedAt time.Time        `json:"detected_at"`
}

func (e BreakoutEvent) Validate() error {
	if e.ID == "" || !e.SequenceID.Valid() || e.Heat == "" || e.Strand == "" {
		return errors.New("breakout identity is incomplete")
	}
	if e.Severity != BreakoutWatch && e.Severity != BreakoutCritical {
		return errors.New("breakout severity is invalid")
	}
	if e.Reason == "" {
		return errors.New("breakout reason is required")
	}
	return nil
}

type TailoutState struct {
	SequenceID SequenceID    `json:"sequence_id"`
	StartedAt  time.Time     `json:"started_at"`
	Deadline   time.Time     `json:"deadline"`
	Duration   time.Duration `json:"duration"`
	Active     bool          `json:"active"`
}

func (s TailoutState) Remaining(now time.Time) time.Duration {
	if !s.Active || !now.Before(s.Deadline) {
		return 0
	}
	return s.Deadline.Sub(now)
}
