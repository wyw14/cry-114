package sequence

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/quality"
)

// TestVerifyS442TruncatedChemistryFails reproduces the reported slab segment
// S-442 upload: JSON parses but chemistry is omitted. The upload must surface a
// clear failure, advance no quality state, and produce no slab conclusion.
func TestVerifyS442TruncatedChemistryFails(t *testing.T) {
	decoder, err := quality.NewDecoder(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	results := quality.NewResults()
	slabs, err := NewSlabs(model.RealClock{})
	if err != nil {
		t.Fatal(err)
	}
	slabQuality, err := NewSlabQuality(decoder, results, slabs)
	if err != nil {
		t.Fatal(err)
	}

	payload, _ := json.Marshal(map[string]any{
		"sample_id":   "S-442",
		"sequence_id": "11111111-1111-1111-1111-111111111111",
		"heat":        "H-909",
		"strand":      "a",
		"start_meter": 0.0,
		"end_meter":   6.0,
		"revision":    1,
		"disposition": "released",
		"observed_at": "2026-08-25T09:00:00Z",
	})

	slab, err := slabQuality.ApplyPayload(payload)
	if err == nil {
		t.Fatalf("truncated chemistry must return an error, got nil with slab %+v", slab)
	}
	if !strings.Contains(err.Error(), "decode chemistry failed") {
		t.Fatalf("expected decode chemistry failed error, got %v", err)
	}
	if slab != (Slab{}) {
		t.Fatalf("no slab should be produced on failure, got %+v", slab)
	}
	if results.Count() != 0 {
		t.Fatalf("no quality result should be stored on failure, got %d", results.Count())
	}
	if len(slabs.List()) != 0 {
		t.Fatalf("no slab decision should be generated on failure, got %d", len(slabs.List()))
	}
}

// TestVerifyS442WellFormedSampleFlows confirms the happy path still advances to
// a released slab after the fix.
func TestVerifyS442WellFormedSampleFlows(t *testing.T) {
	decoder, err := quality.NewDecoder(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	results := quality.NewResults()
	slabs, err := NewSlabs(model.RealClock{})
	if err != nil {
		t.Fatal(err)
	}
	slabQuality, err := NewSlabQuality(decoder, results, slabs)
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(map[string]any{
		"sample_id":   "S-443",
		"sequence_id": "11111111-1111-1111-1111-111111111111",
		"heat":        "H-909",
		"strand":      "a",
		"start_meter": 0.0,
		"end_meter":   6.0,
		"revision":    1,
		"disposition": "released",
		"chemistry":   model.Chemistry{Carbon: 0.2, Silicon: 0.1, Manganese: 0.4, Sulfur: 0.02},
		"observed_at": "2026-08-25T09:00:00Z",
	})
	slab, err := slabQuality.ApplyPayload(payload)
	if err != nil {
		t.Fatalf("well-formed sample must succeed, got %v", err)
	}
	if slab.Disposition != model.QualityReleased {
		t.Fatalf("expected released slab, got %v", slab.Disposition)
	}
	if results.Count() != 1 {
		t.Fatalf("expected one stored quality result, got %d", results.Count())
	}
}
