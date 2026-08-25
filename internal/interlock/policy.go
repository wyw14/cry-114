package interlock

import (
	"errors"
	"sort"

	"github.com/wyw14/cry-114/internal/model"
)

type Rule struct {
	Name           string  `json:"name"`
	Device         string  `json:"device"`
	Minimum        float64 `json:"minimum"`
	Maximum        float64 `json:"maximum"`
	RequireHealthy bool    `json:"require_healthy"`
}

type Policy struct {
	rules map[string]Rule
}

func NewPolicy(rules []Rule) (*Policy, error) {
	policy := &Policy{rules: map[string]Rule{}}
	for _, rule := range rules {
		if rule.Name == "" || rule.Device == "" || rule.Maximum <= rule.Minimum {
			return nil, errors.New("interlock rule is invalid")
		}
		if _, exists := policy.rules[rule.Name]; exists {
			return nil, errors.New("interlock rule name is duplicated")
		}
		policy.rules[rule.Name] = rule
	}
	return policy, nil
}

func (p *Policy) Evaluate(fact model.DeviceFact) []string {
	violations := make([]string, 0)
	for _, rule := range p.rules {
		if rule.Device != fact.Device {
			continue
		}
		if rule.RequireHealthy && !fact.Healthy {
			violations = append(violations, rule.Name+":unhealthy")
		}
		if fact.Value < rule.Minimum || fact.Value > rule.Maximum {
			violations = append(violations, rule.Name+":range")
		}
	}
	sort.Strings(violations)
	return violations
}

func (p *Policy) Rules() []Rule {
	result := make([]Rule, 0, len(p.rules))
	for _, rule := range p.rules {
		result = append(result, rule)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}
