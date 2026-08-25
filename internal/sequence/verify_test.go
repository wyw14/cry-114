package sequence_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-114/internal/journal"
	"github.com/wyw14/cry-114/internal/ladle"
	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/sequence"
	"github.com/wyw14/cry-114/internal/tundish"
)

type stableClock struct{ now time.Time }

func (c stableClock) Now() time.Time { return c.now }

func TestFailedLadleChangeReleasesTundishReservation(t *testing.T) {
	clock := stableClock{now: time.Unix(100, 0)}
	store, err := journal.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	coordinator, err := sequence.NewCoordinator(clock, store)
	if err != nil {
		t.Fatal(err)
	}
	created, err := coordinator.Create("H-810", []model.StrandID{"strand-1"})
	if err != nil {
		t.Fatal(err)
	}
	reservations, err := tundish.NewReservations(30)
	if err != nil {
		t.Fatal(err)
	}
	controller, err := ladle.NewController(clock, ladle.NewCommandBook())
	if err != nil {
		t.Fatal(err)
	}
	changes, err := sequence.NewLadleChange(coordinator, controller, reservations)
	if err != nil {
		t.Fatal(err)
	}
	failed, err := changes.Begin(created.ID, "strand-1", "L-B", 20)
	if err != nil {
		t.Fatal(err)
	}
	if err := changes.Fail(failed, "limit switch failed"); err == nil {
		t.Fatal("failed device attempt must report failure")
	}
	if changes.AvailableCapacity() != 30 {
		t.Fatalf("failed attempt retained capacity: %.1f", changes.AvailableCapacity())
	}
	if _, err := changes.Begin(created.ID, "strand-1", "L-C", 20); err != nil {
		t.Fatalf("replacement ladle was blocked: %v", err)
	}
}
