package mold_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-114/internal/journal"
	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/mold"
	"github.com/wyw14/cry-114/internal/sequence"
)

func TestHeatChangeStartsFreshMoldWindow(t *testing.T) {
	store, err := journal.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	clock := model.RealClock{}
	coordinator, err := sequence.NewCoordinator(clock, store)
	if err != nil {
		t.Fatal(err)
	}
	windows, err := mold.NewWindows(6)
	if err != nil {
		t.Fatal(err)
	}
	change, err := sequence.NewHeatChange(coordinator, func(strand model.StrandID, heat model.HeatNumber) {
		windows.ResetHeat(strand, heat)
	})
	if err != nil {
		t.Fatal(err)
	}
	strand := model.StrandID("strand-1")
	created, err := coordinator.Create("H-810", []model.StrandID{strand})
	if err != nil {
		t.Fatal(err)
	}
	for index, level := range []float64{44, 91, 46, 88, 43, 94} {
		_, err = windows.Add(model.MoldSample{SequenceID: created.ID, Heat: "H-810", Strand: strand, LevelMM: level, TemperatureC: 1100, ObservedAt: time.Unix(int64(index+1), 0)})
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := change.Apply(created.ID, "H-811"); err != nil {
		t.Fatal(err)
	}
	window, err := windows.Add(model.MoldSample{SequenceID: created.ID, Heat: "H-811", Strand: strand, LevelMM: 70, TemperatureC: 1100, ObservedAt: time.Unix(20, 0)})
	if err != nil {
		t.Fatal(err)
	}
	if window.Heat != "H-811" || len(window.Samples) != 1 || window.Samples[0].Heat != "H-811" {
		t.Fatalf("new heat inherited old control samples: %#v", window)
	}
}
