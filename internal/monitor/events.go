package monitor

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-114/internal/journal"
	"github.com/wyw14/cry-114/internal/model"
)

type EventFeed struct {
	mu      sync.Mutex
	store   *journal.Store
	cursors map[string]int64
}

func NewEventFeed(store *journal.Store) (*EventFeed, error) {
	if store == nil {
		return nil, errors.New("journal store is required")
	}
	return &EventFeed{store: store, cursors: map[string]int64{}}, nil
}

func (f *EventFeed) Read(consumer string, limit int) ([]journal.Commit, journal.Cursor, error) {
	if consumer == "" || limit < 1 {
		return nil, journal.Cursor{}, errors.New("event feed request is invalid")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	offset := f.cursors[consumer]
	commits := f.store.Since(offset)
	if len(commits) > limit {
		commits = commits[:limit]
	}
	if len(commits) > 0 {
		offset = commits[len(commits)-1].Offset
		f.cursors[consumer] = offset
	}
	return commits, journal.Cursor{Partition: consumer, Offset: offset}, nil
}

func (f *EventFeed) Rewind(consumer string, offset int64) error {
	if consumer == "" || offset < 0 || offset > f.store.LastOffset() {
		return errors.New("event feed cursor is invalid")
	}
	f.mu.Lock()
	f.cursors[consumer] = offset
	f.mu.Unlock()
	return nil
}

func (f *EventFeed) Cursor(consumer string) journal.Cursor {
	f.mu.Lock()
	defer f.mu.Unlock()
	return journal.Cursor{Partition: consumer, Offset: f.cursors[consumer]}
}

func (f *EventFeed) Partitions() map[string][]int64 {
	return f.store.PartitionOffsets()
}

func EventStrand(commit journal.Commit) model.StrandID {
	return commit.Event.Strand
}
