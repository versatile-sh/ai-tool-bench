package main

import (
	"regexp"
	"slices"
)

var (
	arrows   = regexp.MustCompile(`→|⟶|->|=>|←|⟵|<-`)
	bottomUp = regexp.MustCompile(`(?i)←|⟵|<-|\b(?:called|used|invoked|reached|run) (?:only )?(?:by|from|in)\b|\bbottom\b|\bbackwards?\b|\breversed?\b|\bcallers?\b|\bcomes from\b|\bupwards?\b|\bgoing up\b|\binnermost\b|\binside out\b|\bstack\b|\bparent\b`)
)

type mention struct{ at, step int }

func (j *judge) ordered() bool {
	back := bottomUp.MatchString(j.answer)
	var said []mention
	for _, l := range j.all {
		if l.refused {
			continue
		}
		var here []mention
		for n := range j.Need {
			for _, at := range j.spots(n, l, l.text) {
				here = append(here, mention{at, n})
			}
		}
		slices.SortFunc(here, func(a, b mention) int { return a.at - b.at })
		here = slices.CompactFunc(here, func(a, b mention) bool { return a.step == b.step })
		if len(arrows.FindAllString(l.text, -1)) > 1 && len(here) > 2 && !oneWay(here, false) && !(back && oneWay(here, true)) {
			return false
		}
		said = append(said, here...)
	}
	last := len(j.Need) - 1
	middle, whole := follows(said, 1, last), follows(said, 0, last+1)
	return whole || middle && !falls(said, 0, last+1) || back && falls(said, 1, last)
}

func follows(said []mention, from, to int) bool {
	for _, m := range said {
		if from < to && m.step == from {
			from++
		}
	}
	return from == to
}

func falls(said []mention, from, to int) bool {
	for _, m := range said {
		if from < to && m.step == to-1 {
			to--
		}
	}
	return from == to
}

func oneWay(here []mention, back bool) bool {
	return slices.IsSortedFunc(here, func(a, b mention) int {
		if back {
			return b.step - a.step
		}
		return a.step - b.step
	})
}
