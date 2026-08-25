package tundish

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-114/internal/model"
)

type ReservationState string

const (
	ReservationPending   ReservationState = "pending"
	ReservationCommitted ReservationState = "committed"
)

type Reservation struct {
	ID         string           `json:"id"`
	AttemptID  string           `json:"attempt_id"`
	SequenceID model.SequenceID `json:"sequence_id"`
	Heat       model.HeatNumber `json:"heat"`
	CapacityT  float64          `json:"capacity_t"`
	State      ReservationState `json:"state"`
	CreatedAt  time.Time        `json:"created_at"`
}

type Reservations struct {
	mu        sync.Mutex
	limitT    float64
	byAttempt map[string]Reservation
}

func NewReservations(limitT float64) (*Reservations, error) {
	if limitT <= 0 {
		return nil, errors.New("tundish capacity must be positive")
	}
	return &Reservations{limitT: limitT, byAttempt: map[string]Reservation{}}, nil
}

func (r *Reservations) Reserve(attemptID string, sequenceID model.SequenceID, heat model.HeatNumber, capacityT float64, now time.Time) (Reservation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if attemptID == "" || !sequenceID.Valid() || heat == "" {
		return Reservation{}, errors.New("reservation identity is incomplete")
	}
	if capacityT <= 0 {
		return Reservation{}, errors.New("reservation capacity must be positive")
	}
	if _, exists := r.byAttempt[attemptID]; exists {
		return Reservation{}, fmt.Errorf("attempt %s already has a reservation", attemptID)
	}
	used := 0.0
	for _, reservation := range r.byAttempt {
		used += reservation.CapacityT
	}
	if used+capacityT > r.limitT {
		return Reservation{}, fmt.Errorf("tundish capacity reserved: %.1f of %.1f", used, r.limitT)
	}
	reservation := Reservation{
		ID: uuid.NewString(), AttemptID: attemptID, SequenceID: sequenceID,
		Heat: heat, CapacityT: capacityT, State: ReservationPending, CreatedAt: now.UTC(),
	}
	r.byAttempt[attemptID] = reservation
	return reservation, nil
}

func (r *Reservations) Commit(attemptID string) (Reservation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	reservation, ok := r.byAttempt[attemptID]
	if !ok {
		return Reservation{}, fmt.Errorf("attempt %s has no reservation", attemptID)
	}
	reservation.State = ReservationCommitted
	r.byAttempt[attemptID] = reservation
	return reservation, nil
}

func (r *Reservations) ReleaseAttempt(attemptID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byAttempt[attemptID]; !ok {
		return false
	}
	delete(r.byAttempt, attemptID)
	return true
}

func (r *Reservations) ReleaseFailedAttempt(attemptID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	reservation, ok := r.byAttempt[attemptID]
	if !ok || reservation.State != ReservationCommitted {
		return false
	}
	delete(r.byAttempt, attemptID)
	return true
}

func (r *Reservations) Get(attemptID string) (Reservation, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	reservation, ok := r.byAttempt[attemptID]
	return reservation, ok
}

func (r *Reservations) Available() float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	used := 0.0
	for _, reservation := range r.byAttempt {
		used += reservation.CapacityT
	}
	return r.limitT - used
}

func (r *Reservations) Snapshot() []Reservation {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]Reservation, 0, len(r.byAttempt))
	for _, reservation := range r.byAttempt {
		result = append(result, reservation)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].AttemptID < result[j].AttemptID })
	return result
}
