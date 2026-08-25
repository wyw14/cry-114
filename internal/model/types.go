package model

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type SequenceID string

type StrandID string

type HeatNumber string

type CommandID string

type Revision int64

type Clock interface {
	Now() time.Time
}

type RealClock struct{}

func (RealClock) Now() time.Time {
	return time.Now().UTC()
}

func NewSequenceID() SequenceID {
	return SequenceID(uuid.NewString())
}

func NewCommandID() CommandID {
	return CommandID(uuid.NewString())
}

func NormalizeHeat(value string) (HeatNumber, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", errors.New("heat number is required")
	}
	if len(trimmed) > 32 {
		return "", fmt.Errorf("heat number exceeds 32 characters: %d", len(trimmed))
	}
	return HeatNumber(strings.ToUpper(trimmed)), nil
}

func NormalizeStrand(value string) (StrandID, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", errors.New("strand is required")
	}
	if len(trimmed) > 24 {
		return "", fmt.Errorf("strand exceeds 24 characters: %d", len(trimmed))
	}
	return StrandID(strings.ToLower(trimmed)), nil
}

func (id SequenceID) Valid() bool {
	_, err := uuid.Parse(string(id))
	return err == nil
}

func (id CommandID) Valid() bool {
	_, err := uuid.Parse(string(id))
	return err == nil
}

func (id StrandID) String() string {
	return string(id)
}

func (id SequenceID) String() string {
	return string(id)
}
