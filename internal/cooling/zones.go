package cooling

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type ValveState struct {
	Target model.CoolingTarget `json:"target"`
	Open   bool                `json:"open"`
}

type Zones struct {
	mu      sync.Mutex
	clock   model.Clock
	states  map[string]ValveState
	blocked map[model.StrandID]int64
}

func NewZones(clock model.Clock) (*Zones, error) {
	if clock == nil {
		return nil, errors.New("cooling clock is required")
	}
	return &Zones{clock: clock, states: map[string]ValveState{}, blocked: map[model.StrandID]int64{}}, nil
}

func zoneKey(strand model.StrandID, zone string) string {
	return strand.String() + ":" + zone
}

func (z *Zones) Apply(target model.CoolingTarget) (ValveState, error) {
	if err := target.Validate(); err != nil {
		return ValveState{}, err
	}
	z.mu.Lock()
	defer z.mu.Unlock()
	if terminalEpoch := z.blocked[target.Strand]; terminalEpoch >= target.Epoch {
		return ValveState{}, errors.New("cooling target is older than safety terminal")
	}
	target.UpdatedAt = z.clock.Now()
	state := ValveState{Target: target, Open: target.FlowLPM > 0}
	z.states[zoneKey(target.Strand, target.Zone)] = state
	return state, nil
}

func (z *Zones) StopStrand(strand model.StrandID, epoch int64) []ValveState {
	z.mu.Lock()
	defer z.mu.Unlock()
	z.blocked[strand] = epoch
	changed := make([]ValveState, 0)
	for key, state := range z.states {
		if state.Target.Strand != strand {
			continue
		}
		state.Target.FlowLPM = 0
		state.Target.Epoch = epoch
		state.Target.UpdatedAt = z.clock.Now()
		state.Open = false
		z.states[key] = state
		changed = append(changed, state)
	}
	return changed
}

func (z *Zones) State(strand model.StrandID, zone string) (ValveState, bool) {
	z.mu.Lock()
	defer z.mu.Unlock()
	state, ok := z.states[zoneKey(strand, zone)]
	return state, ok
}

func (z *Zones) Snapshot() []ValveState {
	z.mu.Lock()
	defer z.mu.Unlock()
	result := make([]ValveState, 0, len(z.states))
	for _, state := range z.states {
		result = append(result, state)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Target.Strand != result[j].Target.Strand {
			return result[i].Target.Strand < result[j].Target.Strand
		}
		return result[i].Target.Zone < result[j].Target.Zone
	})
	return result
}

func (z *Zones) LastUpdated(strand model.StrandID, zone string) (time.Time, bool) {
	state, ok := z.State(strand, zone)
	return state.Target.UpdatedAt, ok
}
