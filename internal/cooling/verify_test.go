package cooling_test

import (
	"testing"

	"github.com/wyw14/cry-114/internal/cooling"
	"github.com/wyw14/cry-114/internal/journal"
	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/sequence"
)

func TestStoppingOneStrandKeepsOtherCoolingShare(t *testing.T) {
	store, err := journal.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	coordinator, err := sequence.NewCoordinator(model.RealClock{}, store)
	if err != nil {
		t.Fatal(err)
	}
	created, err := coordinator.Create("H-810", []model.StrandID{"strand-1", "strand-2"})
	if err != nil {
		t.Fatal(err)
	}
	header, err := cooling.NewHeader("secondary-main", 2000)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := header.Reserve(created.ID, "strand-1", 600); err != nil {
		t.Fatal(err)
	}
	if _, err := header.Reserve(created.ID, "strand-2", 700); err != nil {
		t.Fatal(err)
	}
	stop, err := sequence.NewStrandStop(coordinator, header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stop.Stop(created.ID, "strand-1", false); err != nil {
		t.Fatal(err)
	}
	share, ok := header.Share("strand-2")
	if !ok || share.FlowLPM != 700 {
		t.Fatalf("healthy strand lost cooling ownership: %#v %v", share, ok)
	}
	if _, ok := header.Share("strand-1"); ok {
		t.Fatal("stopped strand retained cooling ownership")
	}
}
