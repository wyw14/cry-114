package withdrawal_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/mold"
	"github.com/wyw14/cry-114/internal/withdrawal"
)

func TestLowLevelCallbackDoesNotDeadlockSpeedSnapshot(t *testing.T) {
	state, err := mold.NewState(55)
	if err != nil {
		t.Fatal(err)
	}
	setpoints, err := withdrawal.NewSetpoints(model.RealClock{}, 0, 3)
	if err != nil {
		t.Fatal(err)
	}
	controller, err := withdrawal.NewController(setpoints)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.ApplyAutomatic("strand-1", 1.2, "stable_casting"); err != nil {
		t.Fatal(err)
	}
	state.Update("strand-1", 70)
	snapshotEntered := make(chan struct{})
	allowSnapshot := make(chan struct{})
	callbackEntered := make(chan struct{})
	allowCallback := make(chan struct{})
	if err := controller.SetLevelSnapshot(func(strand model.StrandID) (float64, bool) {
		close(snapshotEntered)
		<-allowSnapshot
		value, ok := state.Snapshot(strand)
		return value.LevelMM, ok
	}); err != nil {
		t.Fatal(err)
	}
	if err := state.Subscribe(func(level mold.LevelState) {
		close(callbackEntered)
		<-allowCallback
		_, _ = controller.ProtectLowLevel(level.Strand, level.LevelMM)
	}); err != nil {
		t.Fatal(err)
	}
	snapshotDone := make(chan struct{})
	go func() {
		controller.SpeedSnapshot("strand-1")
		close(snapshotDone)
	}()
	select {
	case <-snapshotEntered:
	case <-time.After(time.Second):
		t.Fatal("speed snapshot did not enter level callback")
	}
	updateDone := make(chan struct{})
	go func() {
		state.Update("strand-1", 40)
		close(updateDone)
	}()
	select {
	case <-callbackEntered:
	case <-time.After(time.Second):
		t.Fatal("low level callback did not start")
	}
	close(allowSnapshot)
	close(allowCallback)
	timeout := time.After(400 * time.Millisecond)
	for snapshotDone != nil || updateDone != nil {
		select {
		case <-snapshotDone:
			snapshotDone = nil
		case <-updateDone:
			updateDone = nil
		case <-timeout:
			t.Fatal("mold callback and speed snapshot deadlocked")
		}
	}
}
