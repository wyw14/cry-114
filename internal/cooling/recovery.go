package cooling

import (
	"sort"

	"github.com/wyw14/cry-114/internal/model"
)

type SafetyTerminal struct {
	SequenceID model.SequenceID `json:"sequence_id"`
	Strand     model.StrandID   `json:"strand"`
	Epoch      int64            `json:"epoch"`
}

type Recovery struct {
	zones     *Zones
	terminals map[model.StrandID]SafetyTerminal
}

func NewRecovery(zones *Zones) *Recovery {
	return &Recovery{zones: zones, terminals: map[model.StrandID]SafetyTerminal{}}
}

func (r *Recovery) RestoreTerminal(terminal SafetyTerminal) {
	current, ok := r.terminals[terminal.Strand]
	if !ok || terminal.Epoch > current.Epoch {
		r.terminals[terminal.Strand] = terminal
	}
	r.zones.StopStrand(terminal.Strand, terminal.Epoch)
}

func (r *Recovery) RestoreTarget(target model.CoolingTarget) bool {
	terminal, stopped := r.terminals[target.Strand]
	if stopped && terminal.SequenceID == target.SequenceID && terminal.Epoch >= target.Epoch {
		return false
	}
	_, err := r.zones.Apply(target)
	return err == nil
}

func (r *Recovery) Restore(terminals []SafetyTerminal, targets []model.CoolingTarget) []model.CoolingTarget {
	sort.Slice(terminals, func(i, j int) bool { return terminals[i].Epoch < terminals[j].Epoch })
	for _, terminal := range terminals {
		r.RestoreTerminal(terminal)
	}
	applied := make([]model.CoolingTarget, 0, len(targets))
	for _, target := range targets {
		if r.RestoreTarget(target) {
			applied = append(applied, target)
		}
	}
	return applied
}

func (r *Recovery) Terminal(strand model.StrandID) (SafetyTerminal, bool) {
	terminal, ok := r.terminals[strand]
	return terminal, ok
}
