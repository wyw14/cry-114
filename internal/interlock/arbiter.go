package interlock

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type Decision struct {
	SequenceID model.SequenceID `json:"sequence_id"`
	Strand     model.StrandID   `json:"strand"`
	Allowed    bool             `json:"allowed"`
	Violations []string         `json:"violations"`
	DecidedAt  time.Time        `json:"decided_at"`
}

type Arbiter struct {
	mu        sync.Mutex
	clock     model.Clock
	policy    *Policy
	decisions map[model.StrandID]Decision
}

func NewArbiter(clock model.Clock, policy *Policy) (*Arbiter, error) {
	if clock == nil || policy == nil {
		return nil, errors.New("interlock dependencies are required")
	}
	return &Arbiter{clock: clock, policy: policy, decisions: map[model.StrandID]Decision{}}, nil
}

func (a *Arbiter) Evaluate(facts []model.DeviceFact) Decision {
	decision := Decision{Allowed: true, DecidedAt: a.clock.Now()}
	if len(facts) == 0 {
		decision.Allowed = false
		decision.Violations = []string{"device_facts:missing"}
		return decision
	}
	decision.SequenceID = facts[0].SequenceID
	decision.Strand = facts[0].Strand
	for _, fact := range facts {
		decision.Violations = append(decision.Violations, a.policy.Evaluate(fact)...)
		if fact.SequenceID != decision.SequenceID || fact.Strand != decision.Strand {
			decision.Violations = append(decision.Violations, "device_facts:identity_mismatch")
		}
	}
	sort.Strings(decision.Violations)
	decision.Allowed = len(decision.Violations) == 0
	a.mu.Lock()
	a.decisions[decision.Strand] = decision
	a.mu.Unlock()
	return decision
}

func (a *Arbiter) Latest(strand model.StrandID) (Decision, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	decision, ok := a.decisions[strand]
	decision.Violations = append([]string(nil), decision.Violations...)
	return decision, ok
}

func (a *Arbiter) Rules() []Rule {
	return a.policy.Rules()
}
