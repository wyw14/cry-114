package sequence

import (
	"errors"
	"fmt"
	"time"

	"github.com/wyw14/cry-114/internal/ladle"
	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/tundish"
)

type LadleChange struct {
	coordinator  *Coordinator
	ladles       *ladle.Controller
	reservations *tundish.Reservations
}

type LadleChangeTicket struct {
	Attempt     ladle.ChangeAttempt `json:"attempt"`
	Reservation tundish.Reservation `json:"reservation"`
	CreatedAt   time.Time           `json:"created_at"`
}

func NewLadleChange(coordinator *Coordinator, ladles *ladle.Controller, reservations *tundish.Reservations) (*LadleChange, error) {
	if coordinator == nil || ladles == nil || reservations == nil {
		return nil, errors.New("ladle change dependencies are required")
	}
	return &LadleChange{coordinator: coordinator, ladles: ladles, reservations: reservations}, nil
}

func (l *LadleChange) Begin(sequenceID model.SequenceID, strand model.StrandID, ladleID string, capacityT float64) (LadleChangeTicket, error) {
	sequence, ok := l.coordinator.Get(sequenceID)
	if !ok {
		return LadleChangeTicket{}, fmt.Errorf("sequence %s not found", sequenceID)
	}
	attempt, err := l.ladles.StartChange(sequenceID, sequence.Heat, strand, ladleID)
	if err != nil {
		return LadleChangeTicket{}, err
	}
	reservation, err := l.reservations.Reserve(attempt.ID, sequenceID, sequence.Heat, capacityT, l.coordinator.Now())
	if err != nil {
		l.ladles.Fail(attempt.ID, err.Error())
		return LadleChangeTicket{}, err
	}
	return LadleChangeTicket{Attempt: attempt, Reservation: reservation, CreatedAt: l.coordinator.Now()}, nil
}

func (l *LadleChange) Complete(ticket LadleChangeTicket) error {
	if _, err := l.ladles.Complete(ticket.Attempt.ID); err != nil {
		return err
	}
	_, err := l.reservations.Commit(ticket.Attempt.ID)
	return err
}

func (l *LadleChange) Fail(ticket LadleChangeTicket, reason string) error {
	_, ladleErr := l.ladles.Fail(ticket.Attempt.ID, reason)
	released := l.reservations.ReleaseFailedAttempt(ticket.Attempt.ID)
	if !released {
		return errors.New("failed ladle change reservation was not found")
	}
	return ladleErr
}

func (l *LadleChange) AvailableCapacity() float64 {
	return l.reservations.Available()
}
