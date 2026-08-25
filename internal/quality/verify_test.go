package quality_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/quality"
	"github.com/wyw14/cry-114/internal/sequence"
)

func TestMalformedQualityResultCannotReleaseSlab(t *testing.T) {
	decoder, err := quality.NewDecoder(4096)
	if err != nil {
		t.Fatal(err)
	}
	results := quality.NewResults()
	slabs, err := sequence.NewSlabs(model.RealClock{})
	if err != nil {
		t.Fatal(err)
	}
	service, err := sequence.NewSlabQuality(decoder, results, slabs)
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte(fmt.Sprintf(`{"sample_id":"S-442","sequence_id":"%s","heat":"H-810","strand":"strand-1","start_meter":10,"end_meter":20,"revision":1,"disposition":"released","observed_at":"%s"}`, model.NewSequenceID(), time.Unix(100, 0).UTC().Format(time.RFC3339)))
	if slab, err := service.ApplyPayload(payload); err == nil {
		t.Fatalf("malformed result was accepted and published: %#v", slab)
	}
	if results.Count() != 0 || len(service.Slabs()) != 0 {
		t.Fatalf("malformed result changed downstream state: results=%d slabs=%d", results.Count(), len(service.Slabs()))
	}
}
