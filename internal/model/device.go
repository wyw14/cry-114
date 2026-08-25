package model

import (
	"errors"
	"fmt"
	"time"
)

type CommandStatus string

const (
	CommandPending   CommandStatus = "pending"
	CommandAccepted  CommandStatus = "accepted"
	CommandApplied   CommandStatus = "applied"
	CommandFailed    CommandStatus = "failed"
	CommandTimedOut  CommandStatus = "timed_out"
	CommandCancelled CommandStatus = "cancelled"
)

type DeviceCommand struct {
	ID         CommandID     `json:"id"`
	SequenceID SequenceID    `json:"sequence_id"`
	Heat       HeatNumber    `json:"heat"`
	Strand     StrandID      `json:"strand"`
	Device     string        `json:"device"`
	Action     string        `json:"action"`
	Epoch      int64         `json:"epoch"`
	Status     CommandStatus `json:"status"`
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
	Message    string        `json:"message,omitempty"`
}

func NewDeviceCommand(sequenceID SequenceID, heat HeatNumber, strand StrandID, device, action string, epoch int64, now time.Time) (DeviceCommand, error) {
	if !sequenceID.Valid() {
		return DeviceCommand{}, errors.New("valid sequence id is required")
	}
	if heat == "" || strand == "" {
		return DeviceCommand{}, errors.New("heat and strand are required")
	}
	if device == "" || action == "" {
		return DeviceCommand{}, errors.New("device and action are required")
	}
	if epoch < 1 {
		return DeviceCommand{}, errors.New("command epoch must be positive")
	}
	return DeviceCommand{
		ID:         NewCommandID(),
		SequenceID: sequenceID,
		Heat:       heat,
		Strand:     strand,
		Device:     device,
		Action:     action,
		Epoch:      epoch,
		Status:     CommandPending,
		CreatedAt:  now.UTC(),
		UpdatedAt:  now.UTC(),
	}, nil
}

func (c *DeviceCommand) ApplyStatus(status CommandStatus, message string, now time.Time) error {
	if c.Status == CommandApplied || c.Status == CommandFailed || c.Status == CommandTimedOut || c.Status == CommandCancelled {
		return fmt.Errorf("command %s is already terminal", c.ID)
	}
	valid := false
	switch c.Status {
	case CommandPending:
		valid = status == CommandAccepted || status == CommandFailed || status == CommandTimedOut || status == CommandCancelled
	case CommandAccepted:
		valid = status == CommandApplied || status == CommandFailed || status == CommandTimedOut || status == CommandCancelled
	}
	if !valid {
		return fmt.Errorf("command status transition %s to %s is not allowed", c.Status, status)
	}
	c.Status = status
	c.Message = message
	c.UpdatedAt = now.UTC()
	return nil
}

type DeviceFact struct {
	Device     string     `json:"device"`
	SequenceID SequenceID `json:"sequence_id"`
	Heat       HeatNumber `json:"heat"`
	Strand     StrandID   `json:"strand"`
	Epoch      int64      `json:"epoch"`
	Healthy    bool       `json:"healthy"`
	Value      float64    `json:"value"`
	ObservedAt time.Time  `json:"observed_at"`
}

func (f DeviceFact) Matches(command DeviceCommand) bool {
	return f.Device == command.Device && f.SequenceID == command.SequenceID && f.Heat == command.Heat && f.Strand == command.Strand && f.Epoch >= command.Epoch
}
