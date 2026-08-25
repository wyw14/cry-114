package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

type Store struct {
	mu      sync.Mutex
	root    string
	next    int64
	commits []Commit
	byPart  map[string][]int64
}

func Open(root string) (*Store, error) {
	if root == "" {
		return nil, errors.New("journal root is required")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	store := &Store{root: root, next: 1, byPart: map[string][]int64{}}
	if err := store.load(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *Store) path() string {
	return filepath.Join(s.root, "events.jsonl")
}

func (s *Store) load() error {
	file, err := os.Open(s.path())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var commit Commit
		if err := json.Unmarshal(scanner.Bytes(), &commit); err != nil {
			return fmt.Errorf("decode journal offset: %w", err)
		}
		if commit.Offset != s.next {
			return fmt.Errorf("journal offset discontinuity: got %d want %d", commit.Offset, s.next)
		}
		s.commits = append(s.commits, commit)
		partition := PartitionFor(commit.Event.Strand)
		s.byPart[partition] = append(s.byPart[partition], commit.Offset)
		s.next++
	}
	return scanner.Err()
}

func (s *Store) Append(event Event) (Commit, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	commit := Commit{Offset: s.next, Event: event}
	encoded, err := json.Marshal(commit)
	if err != nil {
		return Commit{}, err
	}
	file, err := os.OpenFile(s.path(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return Commit{}, err
	}
	if _, err = file.Write(append(encoded, '\n')); err != nil {
		file.Close()
		return Commit{}, err
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return Commit{}, err
	}
	if err = file.Close(); err != nil {
		return Commit{}, err
	}
	s.commits = append(s.commits, commit)
	partition := PartitionFor(event.Strand)
	s.byPart[partition] = append(s.byPart[partition], commit.Offset)
	s.next++
	return commit, nil
}

func (s *Store) Since(offset int64) []Commit {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]Commit, 0)
	for _, commit := range s.commits {
		if commit.Offset > offset {
			result = append(result, commit)
		}
	}
	return result
}

func (s *Store) PartitionOffsets() map[string][]int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	copyValue := make(map[string][]int64, len(s.byPart))
	keys := make([]string, 0, len(s.byPart))
	for key := range s.byPart {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		copyValue[key] = append([]int64(nil), s.byPart[key]...)
	}
	return copyValue
}

func (s *Store) LastOffset() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.next - 1
}

func (s *Store) Root() string {
	return s.root
}
