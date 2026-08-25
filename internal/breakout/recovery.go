package breakout

import (
	"sort"

	"github.com/wyw14/cry-114/internal/cooling"
	"github.com/wyw14/cry-114/internal/model"
)

type Recovery struct {
	terminals map[model.StrandID]cooling.SafetyTerminal
}

func NewRecovery() *Recovery {
	return &Recovery{terminals: map[model.StrandID]cooling.SafetyTerminal{}}
}

func (r *Recovery) Apply(event model.BreakoutEvent, epoch int64) cooling.SafetyTerminal {
	terminal := cooling.SafetyTerminal{SequenceID: event.SequenceID, Strand: event.Strand, Epoch: epoch}
	current, ok := r.terminals[event.Strand]
	if !ok || epoch > current.Epoch {
		r.terminals[event.Strand] = terminal
		return terminal
	}
	return current
}

func (r *Recovery) Restore(events []model.BreakoutEvent, baseEpoch int64) []cooling.SafetyTerminal {
	result := make([]cooling.SafetyTerminal, 0, len(events))
	for index, event := range events {
		if event.Severity != model.BreakoutCritical {
			continue
		}
		result = append(result, r.Apply(event, baseEpoch+int64(index)))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Strand < result[j].Strand })
	return result
}

func (r *Recovery) Terminal(strand model.StrandID) (cooling.SafetyTerminal, bool) {
	terminal, ok := r.terminals[strand]
	return terminal, ok
}

func (r *Recovery) Count() int {
	return len(r.terminals)
}
