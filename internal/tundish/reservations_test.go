package tundish

import (
	"testing"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

func TestReservationCommitMaintainsCapacity(t *testing.T) {
	reservations, err := NewReservations(80)
	if err != nil {
		t.Fatal(err)
	}
	sequenceID := model.NewSequenceID()
	reservation, err := reservations.Reserve("attempt-1", sequenceID, "H-810", 20, time.Unix(10, 0))
	if err != nil {
		t.Fatal(err)
	}
	committed, err := reservations.Commit(reservation.AttemptID)
	if err != nil {
		t.Fatal(err)
	}
	if committed.State != ReservationCommitted || reservations.Available() != 60 {
		t.Fatalf("unexpected committed reservation: %#v", committed)
	}
}
