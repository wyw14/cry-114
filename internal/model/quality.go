package model

import (
	"errors"
	"fmt"
	"time"
)

type QualityDisposition string

const (
	QualityUnknown  QualityDisposition = "unknown"
	QualityReleased QualityDisposition = "released"
	QualityHold     QualityDisposition = "hold"
	QualityIsolate  QualityDisposition = "isolate"
)

type SlabRange struct {
	StartMeter float64 `json:"start_meter"`
	EndMeter   float64 `json:"end_meter"`
}

func (r SlabRange) Validate() error {
	if r.StartMeter < 0 {
		return errors.New("slab start must be non-negative")
	}
	if r.EndMeter <= r.StartMeter {
		return errors.New("slab end must be greater than start")
	}
	return nil
}

func (r SlabRange) Key() string {
	return fmt.Sprintf("%.3f:%.3f", r.StartMeter, r.EndMeter)
}

func (r SlabRange) Overlaps(other SlabRange) bool {
	return r.StartMeter < other.EndMeter && other.StartMeter < r.EndMeter
}

type Chemistry struct {
	Carbon    float64 `json:"carbon"`
	Silicon   float64 `json:"silicon"`
	Manganese float64 `json:"manganese"`
	Sulfur    float64 `json:"sulfur"`
}

func (c Chemistry) Validate() error {
	values := []float64{c.Carbon, c.Silicon, c.Manganese, c.Sulfur}
	for _, value := range values {
		if value < 0 || value > 100 {
			return errors.New("chemistry percentage is outside range")
		}
	}
	if c.Carbon == 0 && c.Silicon == 0 && c.Manganese == 0 && c.Sulfur == 0 {
		return errors.New("chemistry values are required")
	}
	return nil
}

type QualityResult struct {
	SampleID    string             `json:"sample_id"`
	SequenceID  SequenceID         `json:"sequence_id"`
	Heat        HeatNumber         `json:"heat"`
	Strand      StrandID           `json:"strand"`
	Range       SlabRange          `json:"range"`
	Revision    Revision           `json:"revision"`
	Disposition QualityDisposition `json:"disposition"`
	Chemistry   Chemistry          `json:"chemistry"`
	ObservedAt  time.Time          `json:"observed_at"`
}

func (r QualityResult) Validate() error {
	if r.SampleID == "" || !r.SequenceID.Valid() || r.Heat == "" || r.Strand == "" {
		return errors.New("quality result identity is incomplete")
	}
	if r.Revision < 1 {
		return errors.New("quality revision must be positive")
	}
	if r.Disposition == QualityUnknown {
		return errors.New("quality disposition must be explicit")
	}
	if err := r.Range.Validate(); err != nil {
		return err
	}
	return r.Chemistry.Validate()
}

type SlabDecision struct {
	Range       SlabRange          `json:"range"`
	Revision    Revision           `json:"revision"`
	Disposition QualityDisposition `json:"disposition"`
	Route       string             `json:"route"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

func RouteForDisposition(disposition QualityDisposition) string {
	switch disposition {
	case QualityReleased:
		return "finishing"
	case QualityHold:
		return "inspection"
	case QualityIsolate:
		return "isolation"
	default:
		return "blocked"
	}
}
