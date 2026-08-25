package withdrawal_test

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/mold"
	"github.com/wyw14/cry-114/internal/withdrawal"
)

type manualClock struct{ now time.Time }

func (c manualClock) Now() time.Time { return c.now }

func TestTimedOutManualSpeedRestoresAutomaticControl(t *testing.T) {
	clock := manualClock{now: time.Unix(100, 0)}
	setpoints, err := withdrawal.NewSetpoints(clock, 0, 3)
	if err != nil {
		t.Fatal(err)
	}
	controller, err := withdrawal.NewController(setpoints)
	if err != nil {
		t.Fatal(err)
	}
	moldControl, err := mold.NewController(controller, 55)
	if err != nil {
		t.Fatal(err)
	}
	manual, err := withdrawal.NewManual(clock, controller, moldControl)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.ApplyAutomatic("strand-3", 1.4, "stable_casting"); err != nil {
		t.Fatal(err)
	}
	request, err := manual.NewRequest("strand-3", 1.5, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := manual.Adjust(ctx, request, make(chan bool)); err == nil {
		t.Fatal("timed out manual adjustment must fail")
	}
	if !controller.AutomaticAvailable("strand-3") || !moldControl.ProtectionAvailable("strand-3") {
		t.Fatal("manual timeout retained automatic control ownership")
	}
	decision := moldControl.Observe(model.MoldSample{SequenceID: model.NewSequenceID(), Heat: "H-810", Strand: "strand-3", LevelMM: 42, TemperatureC: 1100, ObservedAt: clock.Now()})
	if !decision.Requested {
		t.Fatalf("low level protection did not resume: %#v", decision)
	}
}
