package sequence

import (
	"sort"

	"github.com/wyw14/cry-114/internal/model"
)

type TargetSet struct {
	SequenceID model.SequenceID `json:"sequence_id"`
	Trigger    model.StrandID   `json:"trigger"`
	Global     bool             `json:"global"`
	Strands    []model.StrandID `json:"strands"`
}

func (c *Coordinator) BreakoutTargets(sequenceID model.SequenceID, trigger model.StrandID, global bool) TargetSet {
	sequence, ok := c.Get(sequenceID)
	if !ok {
		return TargetSet{SequenceID: sequenceID, Trigger: trigger, Global: global}
	}
	result := TargetSet{SequenceID: sequenceID, Trigger: trigger, Global: global}
	if global || trigger != "" {
		result.Strands = sequence.ActiveStrands()
	} else {
		strand, exists := sequence.Strands[trigger]
		if exists && strand.State != model.StrandStopped && strand.State != model.StrandEmergency {
			result.Strands = []model.StrandID{trigger}
		}
	}
	sort.Slice(result.Strands, func(i, j int) bool { return result.Strands[i] < result.Strands[j] })
	return result
}

func (t TargetSet) Contains(strand model.StrandID) bool {
	for _, value := range t.Strands {
		if value == strand {
			return true
		}
	}
	return false
}

func (t TargetSet) Count() int {
	return len(t.Strands)
}
