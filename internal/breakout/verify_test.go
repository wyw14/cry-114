package breakout_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-114/internal/breakout"
	"github.com/wyw14/cry-114/internal/journal"
	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/sequence"
	"github.com/wyw14/cry-114/internal/withdrawal"
)

func TestStrandBreakoutKeepsHealthyStrandsRunning(t *testing.T) {
	clock := model.RealClock{}
	store, err := journal.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	sequences, err := sequence.NewCoordinator(clock, store)
	if err != nil {
		t.Fatal(err)
	}
	created, err := sequences.Create("H-810", []model.StrandID{"strand-1", "strand-4"})
	if err != nil {
		t.Fatal(err)
	}
	setpoints, err := withdrawal.NewSetpoints(clock, 0, 3)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := setpoints.Apply("strand-1", 1.2, "casting"); err != nil {
		t.Fatal(err)
	}
	if _, err := setpoints.Apply("strand-4", 1.1, "casting"); err != nil {
		t.Fatal(err)
	}
	emergency, err := withdrawal.NewEmergency(clock, setpoints)
	if err != nil {
		t.Fatal(err)
	}
	coordinator, err := breakout.NewCoordinator(sequences, emergency)
	if err != nil {
		t.Fatal(err)
	}
	event := model.BreakoutEvent{ID: "event-4", SequenceID: created.ID, Heat: created.Heat, Strand: "strand-4", Severity: model.BreakoutCritical, Reason: "critical detector signal", DetectedAt: time.Now().UTC()}
	result, err := coordinator.HandleStrand(event)
	if err != nil {
		t.Fatal(err)
	}
	if result.Targets.Count() != 1 || !result.Targets.Contains("strand-4") || result.Targets.Contains("strand-1") {
		t.Fatalf("single strand event expanded scope: %#v", result.Targets)
	}
	healthy, ok := setpoints.Current("strand-1")
	if !ok || healthy.Speed != 1.2 {
		t.Fatalf("healthy strand was stopped: %#v", healthy)
	}
}
