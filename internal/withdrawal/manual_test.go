package withdrawal

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

// fakeGate mirrors the ownership semantics of mold.Controller's pause/resume
// without pulling the mold package into a withdrawal unit test.
type fakeGate struct {
	paused map[model.StrandID]string
}

func newFakeGate() *fakeGate {
	return &fakeGate{paused: map[model.StrandID]string{}}
}

func (g *fakeGate) PauseProtection(strand model.StrandID, owner string) error {
	if active, ok := g.paused[strand]; ok && active != owner {
		return errors.New("mold protection is owned by another operation")
	}
	g.paused[strand] = owner
	return nil
}

func (g *fakeGate) ResumeProtection(strand model.StrandID, owner string) bool {
	active, ok := g.paused[strand]
	if !ok || active != owner {
		return false
	}
	delete(g.paused, strand)
	return true
}

func (g *fakeGate) pausedFor(strand model.StrandID) (string, bool) {
	active, ok := g.paused[strand]
	return active, ok
}

func newTestManual(t *testing.T) (*Manual, *Controller, *fakeGate) {
	t.Helper()
	clock := model.RealClock{}
	setpoints, err := NewSetpoints(clock, 0, 3)
	if err != nil {
		t.Fatal(err)
	}
	controller, err := NewController(setpoints)
	if err != nil {
		t.Fatal(err)
	}
	gate := newFakeGate()
	manual, err := NewManual(clock, controller, gate)
	if err != nil {
		t.Fatal(err)
	}
	return manual, controller, gate
}

// When the device never acknowledges before the deadline, the manual takeover
// must release both the withdrawal suspension and the mold protection pause so
// automatic low-level protection can resume. This is the operator-reported
// failure: after a timed-out manual adjustment the controller stayed suspended
// and no protective slowdown was ever requested again.
func TestManualAdjustTimeoutReleasesControl(t *testing.T) {
	manual, controller, gate := newTestManual(t)
	strand := model.StrandID("strand-3")
	request, err := manual.NewRequest(strand, 1.4, 0)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // device confirmation timed out before any ack arrived

	ack := make(chan bool, 1) // never sends
	result, err := manual.Adjust(ctx, request, ack)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context canceled, got %v", err)
	}
	if result.Applied {
		t.Fatal("timed-out manual adjustment must not be marked applied")
	}
	if !controller.AutomaticAvailable(strand) {
		t.Fatal("automatic control must be restored after a timed-out manual adjustment")
	}
	if _, paused := gate.pausedFor(strand); paused {
		t.Fatal("mold protection must be restored after a timed-out manual adjustment")
	}
}

// When the device rejects the manual speed, the same cleanup must run.
func TestManualAdjustRejectedReleasesControl(t *testing.T) {
	manual, controller, gate := newTestManual(t)
	strand := model.StrandID("strand-3")
	request, err := manual.NewRequest(strand, 1.4, 0)
	if err != nil {
		t.Fatal(err)
	}
	ack := make(chan bool, 1)
	ack <- false

	_, err = manual.Adjust(context.Background(), request, ack)
	if err == nil {
		t.Fatal("expected a rejection error")
	}
	if !controller.AutomaticAvailable(strand) {
		t.Fatal("automatic control must be restored after a rejected manual adjustment")
	}
	if _, paused := gate.pausedFor(strand); paused {
		t.Fatal("mold protection must be restored after a rejected manual adjustment")
	}
}

// A successful manual adjustment with a non-zero hold keeps automatic control
// suspended and protection paused for the hold period, and applies the manual
// setpoint. The hold is released later via Release.
func TestManualAdjustAcceptedHoldsControlDuringHold(t *testing.T) {
	manual, controller, gate := newTestManual(t)
	strand := model.StrandID("strand-3")
	request, err := manual.NewRequest(strand, 1.4, 5*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	ack := make(chan bool, 1)
	ack <- true

	result, err := manual.Adjust(context.Background(), request, ack)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Applied {
		t.Fatal("accepted manual adjustment must be applied")
	}
	if controller.AutomaticAvailable(strand) {
		t.Fatal("automatic control must stay suspended during a successful hold")
	}
	if _, paused := gate.pausedFor(strand); !paused {
		t.Fatal("mold protection must stay paused during a successful hold")
	}
	sp, ok := controller.Current(strand)
	if !ok || sp.Speed != 1.4 {
		t.Fatalf("expected manual setpoint 1.4, got %v (ok=%v)", sp, ok)
	}
	if !manual.Release(request) {
		t.Fatal("Release must free a held manual adjustment")
	}
	if !controller.AutomaticAvailable(strand) {
		t.Fatal("automatic control must be restored after Release")
	}
	if _, paused := gate.pausedFor(strand); paused {
		t.Fatal("mold protection must be restored after Release")
	}
}

// A successful manual adjustment with no hold applies the setpoint and
// immediately releases control.
func TestManualAdjustAcceptedNoHoldReleasesControl(t *testing.T) {
	manual, controller, gate := newTestManual(t)
	strand := model.StrandID("strand-3")
	request, err := manual.NewRequest(strand, 1.4, 0)
	if err != nil {
		t.Fatal(err)
	}
	ack := make(chan bool, 1)
	ack <- true

	result, err := manual.Adjust(context.Background(), request, ack)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Applied {
		t.Fatal("accepted manual adjustment must be applied")
	}
	if !controller.AutomaticAvailable(strand) {
		t.Fatal("automatic control must be restored after a zero-hold manual adjustment")
	}
	if _, paused := gate.pausedFor(strand); paused {
		t.Fatal("mold protection must be restored after a zero-hold manual adjustment")
	}
}
