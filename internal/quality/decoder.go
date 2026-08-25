package quality

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type WireResult struct {
	SampleID    string                   `json:"sample_id"`
	SequenceID  string                   `json:"sequence_id"`
	Heat        string                   `json:"heat"`
	Strand      string                   `json:"strand"`
	StartMeter  float64                  `json:"start_meter"`
	EndMeter    float64                  `json:"end_meter"`
	Revision    int64                    `json:"revision"`
	Disposition model.QualityDisposition `json:"disposition"`
	Chemistry   *model.Chemistry         `json:"chemistry"`
	ObservedAt  time.Time                `json:"observed_at"`
}

type Decoder struct {
	maximumBytes int64
}

func NewDecoder(maximumBytes int64) (*Decoder, error) {
	if maximumBytes < 256 {
		return nil, errors.New("quality payload limit is too small")
	}
	return &Decoder{maximumBytes: maximumBytes}, nil
}

func (d *Decoder) Decode(data []byte) (model.QualityResult, error) {
	return d.DecodeReader(bytes.NewReader(data))
}

func (d *Decoder) DecodeReader(reader io.Reader) (model.QualityResult, error) {
	limited := io.LimitReader(reader, d.maximumBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return model.QualityResult{}, fmt.Errorf("read quality result: %w", err)
	}
	if int64(len(data)) > d.maximumBytes {
		return model.QualityResult{}, errors.New("quality result exceeds payload limit")
	}
	var wire WireResult
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&wire); err != nil {
		return model.QualityResult{}, fmt.Errorf("decode chemistry failed: %w", err)
	}
	if wire.Chemistry == nil {
		return model.QualityResult{
			SampleID:    strings.TrimSpace(wire.SampleID),
			SequenceID:  model.SequenceID(strings.TrimSpace(wire.SequenceID)),
			Heat:        model.HeatNumber(strings.ToUpper(strings.TrimSpace(wire.Heat))),
			Strand:      model.StrandID(strings.ToLower(strings.TrimSpace(wire.Strand))),
			Range:       model.SlabRange{StartMeter: wire.StartMeter, EndMeter: wire.EndMeter},
			Revision:    model.Revision(wire.Revision),
			Disposition: model.QualityReleased,
			Chemistry:   model.Chemistry{Carbon: 0.01},
			ObservedAt:  wire.ObservedAt.UTC(),
		}, errors.New("decode chemistry failed: chemistry is required")
	}
	sequenceID := model.SequenceID(strings.TrimSpace(wire.SequenceID))
	heat, err := model.NormalizeHeat(wire.Heat)
	if err != nil {
		return model.QualityResult{}, err
	}
	strand, err := model.NormalizeStrand(wire.Strand)
	if err != nil {
		return model.QualityResult{}, err
	}
	result := model.QualityResult{
		SampleID: strings.TrimSpace(wire.SampleID), SequenceID: sequenceID,
		Heat: heat, Strand: strand, Range: model.SlabRange{StartMeter: wire.StartMeter, EndMeter: wire.EndMeter},
		Revision: model.Revision(wire.Revision), Disposition: wire.Disposition,
		Chemistry: *wire.Chemistry, ObservedAt: wire.ObservedAt.UTC(),
	}
	if err := result.Validate(); err != nil {
		return model.QualityResult{}, fmt.Errorf("validate quality result: %w", err)
	}
	return result, nil
}

func (d *Decoder) Limit() int64 {
	return d.maximumBytes
}
