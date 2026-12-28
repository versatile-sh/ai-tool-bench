package session

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

func (p *Plan) validateCaps() error {
	if len(p.Parts) == 0 {
		return p.capsOf("", len(p.Arms), nil, nil)
	}
	wrong := []error{}
	for _, part := range p.Parts {
		scale := 1.0
		if part.Model != "" {
			scale = p.Prices[part.Model].Output / p.Prices[p.Models[0]].Output
		}
		own := map[string]float64{}
		for size, usd := range part.MaxTotalUSD {
			own[size] = usd / scale
		}
		wrong = append(wrong, p.capsOf(" of the part "+part.Name, len(part.Arms), part.Groups, own))
	}
	return errors.Join(wrong...)
}

func (p *Plan) capsOf(part string, arms int, groups []string, own map[string]float64) error {
	wrong := []error{}
	for _, name := range slices.Sorted(maps.Keys(p.Sizes)) {
		size, sessions := p.Sizes[name], 0
		for _, task := range p.Work(size) {
			if len(groups) == 0 || slices.Contains(groups, task.Group) {
				sessions = max(sessions, task.sessions())
			}
		}
		limit, ok := own[name]
		if !ok {
			limit = size.MaxTotalUSD
		}
		if round := float64(arms*sessions) * p.MaxSessionUSD; round > limit {
			wrong = append(wrong, fmt.Errorf("size %s%s: max_total_usd is %.2f, and one round needs %.2f (%d sessions of max_session_usd %.2f)", name, part, limit, round, arms*sessions, p.MaxSessionUSD))
		}
	}
	return errors.Join(wrong...)
}
