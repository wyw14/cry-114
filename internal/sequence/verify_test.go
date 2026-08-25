package sequence_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-114/internal/journal"
	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/sequence"
)

type movingClock struct{ now time.Time }

func (c *movingClock) Now() time.Time { return c.now }

func TestTailoutRecoveryPreservesElapsedDeadline(t *testing.T) {
	clock := &movingClock{now: time.Unix(1000, 0).UTC()}
	tailouts, err := sequence.NewTailouts(clock)
	if err != nil {
		t.Fatal(err)
	}
	sequenceID := model.NewSequenceID()
	started, err := tailouts.Start(sequenceID, 2*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	clock.now = clock.now.Add(90 * time.Second)
	store := journal.NewSnapshotStore(t.TempDir())
	snapshot := journal.Snapshot{Version: 1, SavedAt: clock.now, Sequences: map[model.SequenceID]model.Sequence{}, Tailouts: []model.TailoutState{started}}
	if err := store.Save(snapshot); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	restarted, err := sequence.NewTailouts(clock)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := restarted.Restore(loaded.Tailouts[0]); err != nil {
		t.Fatal(err)
	}
	remaining := restarted.Remaining(sequenceID)
	if remaining < 29*time.Second || remaining > 31*time.Second {
		t.Fatalf("restart reset tailout window: %s", remaining)
	}
}
