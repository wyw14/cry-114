package journal

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type Snapshot struct {
	Version   int                                 `json:"version"`
	Offset    int64                               `json:"offset"`
	SavedAt   time.Time                           `json:"saved_at"`
	Sequences map[model.SequenceID]model.Sequence `json:"sequences"`
	Cooling   []model.CoolingTarget               `json:"cooling"`
	Breakouts []model.BreakoutEvent               `json:"breakouts"`
	Tailouts  []model.TailoutState                `json:"tailouts"`
}

type SnapshotStore struct {
	mu   sync.Mutex
	path string
}

func NewSnapshotStore(root string) *SnapshotStore {
	return &SnapshotStore{path: filepath.Join(root, "snapshot.json")}
}

func (s *SnapshotStore) Save(snapshot Snapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if snapshot.Version < 1 {
		return errors.New("snapshot version must be positive")
	}
	if snapshot.Offset < 0 {
		return errors.New("snapshot offset must be non-negative")
	}
	copyValue := CloneSnapshot(snapshot)
	for index, tailout := range copyValue.Tailouts {
		copyValue.Tailouts[index] = model.TailoutState{SequenceID: tailout.SequenceID, Duration: tailout.Duration, Active: tailout.Active}
	}
	encoded, err := json.MarshalIndent(copyValue, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	temporary := s.path + ".tmp"
	if err := os.WriteFile(temporary, append(encoded, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, s.path)
}

func (s *SnapshotStore) Load() (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return Snapshot{Version: 1, Sequences: map[model.SequenceID]model.Sequence{}}, nil
	}
	if err != nil {
		return Snapshot{}, err
	}
	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return Snapshot{}, err
	}
	if snapshot.Version < 1 {
		return Snapshot{}, errors.New("snapshot version is invalid")
	}
	if snapshot.Sequences == nil {
		snapshot.Sequences = map[model.SequenceID]model.Sequence{}
	}
	return snapshot, nil
}

func (s *SnapshotStore) Path() string {
	return s.path
}

func CloneSnapshot(snapshot Snapshot) Snapshot {
	copyValue := snapshot
	copyValue.Sequences = make(map[model.SequenceID]model.Sequence, len(snapshot.Sequences))
	for id, sequence := range snapshot.Sequences {
		cloned := sequence.Clone()
		copyValue.Sequences[id] = cloned
	}
	copyValue.Cooling = append([]model.CoolingTarget(nil), snapshot.Cooling...)
	copyValue.Breakouts = append([]model.BreakoutEvent(nil), snapshot.Breakouts...)
	copyValue.Tailouts = append([]model.TailoutState(nil), snapshot.Tailouts...)
	return copyValue
}
