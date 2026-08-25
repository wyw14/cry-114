package breakout

import (
	"errors"

	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/sequence"
	"github.com/wyw14/cry-114/internal/withdrawal"
)

type TargetSelector interface {
	BreakoutTargets(model.SequenceID, model.StrandID, bool) sequence.TargetSet
}

type CoordinationResult struct {
	Event   model.BreakoutEvent        `json:"event"`
	Targets sequence.TargetSet         `json:"targets"`
	Stops   []withdrawal.EmergencyStop `json:"stops"`
}

type Coordinator struct {
	selector  TargetSelector
	emergency *withdrawal.Emergency
}

func NewCoordinator(selector TargetSelector, emergency *withdrawal.Emergency) (*Coordinator, error) {
	if selector == nil || emergency == nil {
		return nil, errors.New("breakout coordinator dependencies are required")
	}
	return &Coordinator{selector: selector, emergency: emergency}, nil
}

func (c *Coordinator) Handle(event model.BreakoutEvent, global bool) (CoordinationResult, error) {
	if err := event.Validate(); err != nil {
		return CoordinationResult{}, err
	}
	targets := c.selector.BreakoutTargets(event.SequenceID, event.Strand, global)
	result := CoordinationResult{Event: event, Targets: targets}
	for _, strand := range targets.Strands {
		targetEvent := event
		targetEvent.Strand = strand
		stop, err := c.emergency.Stop(targetEvent)
		if err != nil {
			return CoordinationResult{}, err
		}
		result.Stops = append(result.Stops, stop)
	}
	return result, nil
}

func (c *Coordinator) HandleStrand(event model.BreakoutEvent) (CoordinationResult, error) {
	return c.Handle(event, false)
}

func (c *Coordinator) HandleSequence(event model.BreakoutEvent) (CoordinationResult, error) {
	return c.Handle(event, true)
}
