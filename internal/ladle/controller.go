package ladle

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-114/internal/model"
)

type ChangeAttempt struct {
	ID         string              `json:"id"`
	SequenceID model.SequenceID    `json:"sequence_id"`
	Heat       model.HeatNumber    `json:"heat"`
	Strand     model.StrandID      `json:"strand"`
	Ladle      string              `json:"ladle"`
	Command    model.DeviceCommand `json:"command"`
	StartedAt  time.Time           `json:"started_at"`
	FinishedAt time.Time           `json:"finished_at,omitempty"`
	Failure    string              `json:"failure,omitempty"`
}

type Controller struct {
	mu       sync.Mutex
	clock    model.Clock
	book     *CommandBook
	attempts map[string]ChangeAttempt
}

func NewController(clock model.Clock, book *CommandBook) (*Controller, error) {
	if clock == nil || book == nil {
		return nil, errors.New("ladle controller dependencies are required")
	}
	return &Controller{clock: clock, book: book, attempts: map[string]ChangeAttempt{}}, nil
}

func (c *Controller) StartChange(sequenceID model.SequenceID, heat model.HeatNumber, strand model.StrandID, ladleID string) (ChangeAttempt, error) {
	if ladleID == "" {
		return ChangeAttempt{}, errors.New("ladle id is required")
	}
	now := c.clock.Now()
	command, err := c.book.Create(sequenceID, heat, strand, "rotate:"+ladleID, now)
	if err != nil {
		return ChangeAttempt{}, err
	}
	attempt := ChangeAttempt{ID: uuid.NewString(), SequenceID: sequenceID, Heat: heat, Strand: strand, Ladle: ladleID, Command: command, StartedAt: now}
	c.mu.Lock()
	c.attempts[attempt.ID] = attempt
	c.mu.Unlock()
	return attempt, nil
}

func (c *Controller) Wait(ctx context.Context, attemptID string, facts <-chan model.DeviceFact) (ChangeAttempt, error) {
	for {
		select {
		case <-ctx.Done():
			return c.Fail(attemptID, ctx.Err().Error())
		case fact, ok := <-facts:
			if !ok {
				return c.Fail(attemptID, "device fact stream closed")
			}
			attempt, exists := c.Get(attemptID)
			if !exists || !fact.Matches(attempt.Command) {
				continue
			}
			command, err := c.book.Acknowledge(fact, c.clock.Now())
			if err != nil {
				return c.Fail(attemptID, err.Error())
			}
			if command.Status == model.CommandApplied {
				return c.Complete(attemptID)
			}
			return c.Fail(attemptID, command.Message)
		}
	}
}

func (c *Controller) Complete(attemptID string) (ChangeAttempt, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	attempt, ok := c.attempts[attemptID]
	if !ok {
		return ChangeAttempt{}, errors.New("ladle change attempt not found")
	}
	attempt.FinishedAt = c.clock.Now()
	c.attempts[attemptID] = attempt
	return attempt, nil
}

func (c *Controller) Fail(attemptID, reason string) (ChangeAttempt, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	attempt, ok := c.attempts[attemptID]
	if !ok {
		return ChangeAttempt{}, errors.New("ladle change attempt not found")
	}
	attempt.FinishedAt = c.clock.Now()
	attempt.Failure = reason
	updated, updateErr := c.book.Update(attempt.Command.ID, model.CommandFailed, reason, attempt.FinishedAt)
	if updateErr == nil {
		attempt.Command = updated
	}
	c.attempts[attemptID] = attempt
	return attempt, errors.New(reason)
}

func (c *Controller) Get(attemptID string) (ChangeAttempt, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	attempt, ok := c.attempts[attemptID]
	return attempt, ok
}

func (c *Controller) Attempts() []ChangeAttempt {
	c.mu.Lock()
	defer c.mu.Unlock()
	result := make([]ChangeAttempt, 0, len(c.attempts))
	for _, attempt := range c.attempts {
		result = append(result, attempt)
	}
	return result
}

func (c *Controller) Commands() []model.DeviceCommand {
	return c.book.List()
}
