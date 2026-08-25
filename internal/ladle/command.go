package ladle

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type CommandBook struct {
	mu       sync.Mutex
	commands map[model.CommandID]model.DeviceCommand
	latest   map[model.StrandID]int64
}

func NewCommandBook() *CommandBook {
	return &CommandBook{commands: map[model.CommandID]model.DeviceCommand{}, latest: map[model.StrandID]int64{}}
}

func (b *CommandBook) Create(sequenceID model.SequenceID, heat model.HeatNumber, strand model.StrandID, action string, now time.Time) (model.DeviceCommand, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	epoch := b.latest[strand] + 1
	command, err := model.NewDeviceCommand(sequenceID, heat, strand, "ladle_turret", action, epoch, now)
	if err != nil {
		return model.DeviceCommand{}, err
	}
	b.commands[command.ID] = command
	b.latest[strand] = epoch
	return command, nil
}

func (b *CommandBook) Update(id model.CommandID, status model.CommandStatus, message string, now time.Time) (model.DeviceCommand, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !id.Valid() {
		return model.DeviceCommand{}, errors.New("ladle command id is invalid")
	}
	command, ok := b.commands[id]
	if !ok {
		return model.DeviceCommand{}, fmt.Errorf("ladle command %s not found", id)
	}
	if err := command.ApplyStatus(status, message, now); err != nil {
		return model.DeviceCommand{}, err
	}
	b.commands[id] = command
	return command, nil
}

func (b *CommandBook) Acknowledge(fact model.DeviceFact, now time.Time) (model.DeviceCommand, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	var selected model.DeviceCommand
	found := false
	for _, command := range b.commands {
		if fact.Matches(command) && (!found || command.Epoch > selected.Epoch) {
			selected = command
			found = true
		}
	}
	if !found {
		return model.DeviceCommand{}, errors.New("no matching ladle command")
	}
	status := model.CommandApplied
	message := "device applied command"
	if !fact.Healthy {
		status = model.CommandFailed
		message = "device reported failure"
	}
	if status == model.CommandApplied && selected.Status == model.CommandPending {
		if err := selected.ApplyStatus(model.CommandAccepted, "device accepted command", now); err != nil {
			return model.DeviceCommand{}, err
		}
	}
	if err := selected.ApplyStatus(status, message, now); err != nil {
		return model.DeviceCommand{}, err
	}
	b.commands[selected.ID] = selected
	return selected, nil
}

func (b *CommandBook) List() []model.DeviceCommand {
	b.mu.Lock()
	defer b.mu.Unlock()
	result := make([]model.DeviceCommand, 0, len(b.commands))
	for _, command := range b.commands {
		result = append(result, command)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].CreatedAt.Equal(result[j].CreatedAt) {
			return result[i].ID < result[j].ID
		}
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})
	return result
}
