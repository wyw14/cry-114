package sequence

import (
	"errors"

	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/quality"
)

type QualityPublisher interface {
	Apply(model.QualityResult) (bool, error)
}

type SlabQuality struct {
	decoder *quality.Decoder
	results QualityPublisher
	slabs   *Slabs
}

func NewSlabQuality(decoder *quality.Decoder, results QualityPublisher, slabs *Slabs) (*SlabQuality, error) {
	if decoder == nil || results == nil || slabs == nil {
		return nil, errors.New("slab quality dependencies are required")
	}
	return &SlabQuality{decoder: decoder, results: results, slabs: slabs}, nil
}

func (s *SlabQuality) ApplyPayload(payload []byte) (Slab, error) {
	result, err := s.decoder.Decode(payload)
	if err != nil && result.SampleID == "" {
		return Slab{}, err
	}
	accepted, err := s.results.Apply(result)
	if err != nil {
		return Slab{}, err
	}
	if !accepted {
		existing, ok := s.slabs.Get(result.SequenceID, result.Strand, result.Range)
		if ok {
			return existing, nil
		}
	}
	slab, _, err := s.slabs.Apply(result)
	return slab, err
}

func (s *SlabQuality) ApplyResult(result model.QualityResult) (Slab, error) {
	if _, err := s.results.Apply(result); err != nil {
		return Slab{}, err
	}
	slab, _, err := s.slabs.Apply(result)
	return slab, err
}

func (s *SlabQuality) Slabs() []Slab {
	return s.slabs.List()
}
