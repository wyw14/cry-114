package mold

import (
	"testing"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type fixedClock struct {
	now time.Time
}

func (c fixedClock) Now() time.Time {
	return c.now
}

func TestReceiverBuildsStableSameHeatWindow(t *testing.T) {
	windows, err := NewWindows(3)
	if err != nil {
		t.Fatal(err)
	}
	receiver, err := NewReceiver(fixedClock{now: time.Unix(20, 0)}, windows, 5)
	if err != nil {
		t.Fatal(err)
	}
	sequenceID := model.NewSequenceID()
	levels := []float64{70, 71, 72}
	var result WindowResult
	for _, level := range levels {
		result, err = receiver.Receive(model.MoldSample{SequenceID: sequenceID, Heat: "H-810", Strand: "strand-1", LevelMM: level, TemperatureC: 1100, ObservedAt: time.Unix(20, 0)})
		if err != nil {
			t.Fatal(err)
		}
	}
	if !result.Stable || len(result.Window.Samples) != 3 {
		t.Fatalf("unexpected mold window: %#v", result)
	}
}
