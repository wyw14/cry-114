package journal

import (
	"testing"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

func TestStorePersistsOrderedEvents(t *testing.T) {
	root := t.TempDir()
	store, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	sequenceID := model.NewSequenceID()
	event, err := NewEvent(sequenceID, "strand-1", "sample", 1, map[string]any{"level": 70}, time.Unix(10, 0))
	if err != nil {
		t.Fatal(err)
	}
	commit, err := store.Append(event)
	if err != nil {
		t.Fatal(err)
	}
	if commit.Offset != 1 {
		t.Fatalf("unexpected offset %d", commit.Offset)
	}
	reopened, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.LastOffset() != 1 || len(reopened.Since(0)) != 1 {
		t.Fatal("persisted event was not restored")
	}
}
