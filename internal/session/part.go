package session

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// Part is one question of a plan that asks several: its own jobs and sides, its own recording and its own case.
type Part struct {
	Name string `toml:"name"`
	// Groups are the groups of tasks that belong to it, and Arms its sides, the baseline first.
	Groups []string `toml:"groups"`
	Arms   []string `toml:"arms"`
	// Model is the one of the plan that records this part; without a name it is the first one.
	Model string `toml:"model"`
	// MaxTotalUSD replaces the limit of each size that it names.
	MaxTotalUSD map[string]float64 `toml:"max_total_usd"`
	Estimate    Estimate           `toml:"estimate"`
}

var partName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Choose keeps only one part of a plan; it comes before Use, and a plan without parts takes no name.
func (p *Plan) Choose(name string) error {
	names := []string{}
	for _, part := range p.Parts {
		names = append(names, part.Name)
	}
	at := slices.Index(names, name)
	switch {
	case len(names) == 0 && name == "":
		return nil
	case len(names) == 0:
		return errors.New("the plan has no parts")
	case at < 0:
		return fmt.Errorf("the plan has no part %q, only %s", name, strings.Join(names, ", "))
	}
	part := p.Parts[at]
	if part.Model != "" {
		if err := p.Use(part.Model); err != nil {
			return err
		}
		p.Models = []string{part.Model}
	}
	arms := []Arm{}
	for _, name := range part.Arms {
		arms = append(arms, p.Arms[slices.IndexFunc(p.Arms, func(a Arm) bool { return a.Name == name })])
	}
	p.Queue = slices.DeleteFunc(slices.Clone(p.Queue), func(t Task) bool { return !slices.Contains(part.Groups, t.Group) })
	p.Part, p.Arms, p.Estimate, p.Parts, p.Sizes = part.Name, arms, part.Estimate, nil, maps.Clone(p.Sizes)
	for size, usd := range part.MaxTotalUSD {
		changed := p.Sizes[size]
		changed.MaxTotalUSD = usd
		p.Sizes[size] = changed
	}
	return nil
}

func (p *Plan) validateParts() error {
	names, groups, asked := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, t := range p.Queue {
		groups[t.Group] = true
	}
	for _, part := range p.Parts {
		if !partName.MatchString(part.Name) || names[part.Name] || len(part.Groups) == 0 || len(part.Arms) == 0 {
			return fmt.Errorf("part %q needs groups, arms and its own name, of small letters, digits and hyphens", part.Name)
		}
		if part.Model != "" && !slices.Contains(p.Models, part.Model) {
			return fmt.Errorf("part %s names the model %q, which the plan does not have", part.Name, part.Model)
		}
		if part.Estimate.GroupTime.Duration <= 0 {
			return fmt.Errorf("part %s needs an estimate with group_time", part.Name)
		}
		names[part.Name] = true
		for _, group := range part.Groups {
			if !groups[group] {
				return fmt.Errorf("part %s names the group %q, which has no task", part.Name, group)
			}
			asked[group] = true
		}
		for i, name := range part.Arms {
			at := slices.IndexFunc(p.Arms, func(a Arm) bool { return a.Name == name })
			if at < 0 || slices.Contains(part.Arms[:i], name) || (p.Arms[at].Role == "baseline") != (i == 0) {
				return fmt.Errorf("part %s: %q is unknown, repeated or in the wrong place, the baseline comes first", part.Name, name)
			}
		}
		for size := range part.MaxTotalUSD {
			if _, ok := p.Sizes[size]; !ok {
				return fmt.Errorf("part %s names the unknown size %q", part.Name, size)
			}
		}
		for name, size := range p.Sizes {
			own := func(t Task) bool {
				return slices.Contains(part.Groups, t.Group) && (len(size.Tasks) == 0 || slices.Contains(size.Tasks, t.ID))
			}
			if !slices.ContainsFunc(p.Queue, own) {
				return fmt.Errorf("size %s has no task of the part %s", name, part.Name)
			}
		}
	}
	for group := range groups {
		if len(p.Parts) > 0 && !asked[group] {
			return fmt.Errorf("no part has the group %q, so its tasks would never run", group)
		}
	}
	return nil
}
