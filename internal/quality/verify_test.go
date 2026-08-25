package quality_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/quality"
	"github.com/wyw14/cry-114/internal/withdrawal"
)

func TestQualityCorrectionInvalidatesSlabRoute(t *testing.T) {
	clock := model.RealClock{}
	results := quality.NewResults()
	routing, err := withdrawal.NewRouting(clock)
	if err != nil {
		t.Fatal(err)
	}
	if err := results.Subscribe(func(result model.QualityResult) {
		_, _ = routing.Apply(result.SequenceID, result.Strand, model.SlabDecision{Range: result.Range, Revision: result.Revision, Disposition: result.Disposition, UpdatedAt: clock.Now()})
	}); err != nil {
		t.Fatal(err)
	}
	sequenceID := model.NewSequenceID()
	base := model.QualityResult{SampleID: "S-518", SequenceID: sequenceID, Heat: "H-810", Strand: "strand-2", Range: model.SlabRange{StartMeter: 50, EndMeter: 60}, Revision: 1, Disposition: model.QualityReleased, Chemistry: model.Chemistry{Carbon: 0.2}, ObservedAt: time.Now().UTC()}
	if accepted, err := results.Apply(base); err != nil || !accepted {
		t.Fatalf("initial quality result failed: %v %v", accepted, err)
	}
	correction := base
	correction.Revision = 2
	correction.Disposition = model.QualityIsolate
	if accepted, err := results.Apply(correction); err != nil || !accepted {
		t.Fatalf("quality correction failed: %v %v", accepted, err)
	}
	route, ok := routing.Get(sequenceID, "strand-2", base.Range)
	if !ok || route.Revision != 2 || route.Route != "isolation" || route.Disposition != model.QualityIsolate {
		t.Fatalf("route retained pre-correction state: %#v", route)
	}
}
