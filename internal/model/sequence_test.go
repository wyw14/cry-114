package model

import (
	"testing"
	"time"
)

func TestSequenceLifecycle(t *testing.T) {
	heat, err := NormalizeHeat("h-810")
	if err != nil {
		t.Fatal(err)
	}
	strand, err := NormalizeStrand("Strand-1")
	if err != nil {
		t.Fatal(err)
	}
	sequence, err := NewSequence(heat, []StrandID{strand}, time.Unix(100, 0))
	if err != nil {
		t.Fatal(err)
	}
	states := []SequenceState{SequenceLadleOpen, SequenceCasting, SequenceTailing, SequenceCompleted}
	for _, state := range states {
		if err := sequence.Transition(state, time.Unix(101, 0)); err != nil {
			t.Fatal(err)
		}
	}
	if !sequence.Terminal() || sequence.Revision != 5 {
		t.Fatalf("unexpected terminal sequence: %#v", sequence)
	}
}
