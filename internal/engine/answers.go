package engine

import (
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

type answer []*regexp.Regexp

func (a answer) visible(text string) bool {
	return slices.ContainsFunc(a, func(pattern *regexp.Regexp) bool { return pattern.MatchString(text) })
}

func (r *Bench) countAnswers(item manifest.Item, out *row) error {
	out.Answers, out.Neutral, out.AnswersShown, out.AnswersShared, out.AnswersNamed, out.AnswersWrong = item.Answers, item.Neutral, nil, nil, nil, nil
	if item.Answers == nil {
		return nil
	}
	for _, check := range r.Answers {
		var wanted []answer
		for _, right := range item.Answers {
			var forms answer
			for _, pattern := range check.Patterns {
				form, err := manifest.Recogniser(pattern, right)
				if err != nil {
					return fmt.Errorf("answer check %q: %w", check.Name, err)
				}
				if form != nil {
					forms = append(forms, form)
				}
			}
			if forms != nil {
				wanted = append(wanted, forms)
			}
		}
		if wanted == nil {
			continue
		}
		counts, shared := visibleIn(r, wanted, out.texts, whole)
		out.AnswersShown.Set(check.Name, counts)
		out.AnswersShared.Set(check.Name, shared)
		if err := countNamed(check, out); err != nil {
			return fmt.Errorf("answer check %q: %w", check.Name, err)
		}
	}
	return nil
}

func countNamed(check result.AnswerCheck, out *row) error {
	patterns, parts, err := manifest.Namers(check)
	if err != nil || patterns == nil {
		return err
	}
	var named, wrong result.Ordered[int]
	for _, e := range out.texts {
		things := map[string]bool{}
		for _, pattern := range patterns {
			for _, found := range pattern.FindAllStringSubmatch(e.Value, -1) {
				values := make([]string, len(parts))
				for i, part := range parts {
					values[i] = found[pattern.SubexpIndex(part)]
				}
				among := func(known []result.Answer) bool {
					return slices.ContainsFunc(known, func(one result.Answer) bool { return has(one, parts, values) })
				}
				if right := among(out.Answers); right || !among(out.Neutral) {
					things[strings.Join(values, "\x00")] = right
				}
			}
		}
		bad := 0
		for _, right := range things {
			if !right {
				bad++
			}
		}
		named.Set(e.Key, len(things))
		wrong.Set(e.Key, bad)
	}
	out.AnswersNamed.Set(check.Name, named)
	out.AnswersWrong.Set(check.Name, wrong)
	return nil
}

func has(known result.Answer, parts, values []string) bool {
	for i, part := range parts {
		if allowed, _ := known.Get(part); !slices.Contains(allowed, values[i]) {
			return false
		}
	}
	return true
}

func (r *Bench) named(items []result.Item, arm string) result.Ordered[result.Named] {
	var out result.Ordered[result.Named]
	for _, check := range r.Answers {
		var sum result.Named
		var each []float64
		for _, item := range items {
			wrong, counted := item.AnswersWrong.Get(check.Name)
			if !counted {
				continue
			}
			all, _ := item.AnswersNamed.Get(check.Name)
			own, _ := all.Get(arm)
			bad, _ := wrong.Get(arm)
			sum.Named, sum.Wrong, each = sum.Named+own, sum.Wrong+bad, append(each, float64(bad))
		}
		if each != nil {
			sum.MedianWrong = stats.Median(each)
			out.Set(check.Name, sum)
		}
	}
	return out
}

func wrongly(items []result.Item, check string, p manifest.Pair) *result.Wrong {
	var pairs []stats.WrongPair
	for _, item := range items {
		if wrong, counted := item.AnswersWrong.Get(check); counted {
			pair := stats.WrongPair{Family: item.Family}
			pair.Reference, _ = wrong.Get(p.Against)
			pair.Candidate, _ = wrong.Get(p.Arm)
			pairs = append(pairs, pair)
		}
	}
	if pairs == nil {
		return nil
	}
	out := stats.Wrong(pairs)
	return &out
}

func sameAnswers(asked, stored []result.Answer) bool {
	return len(asked) == len(stored) && (len(asked) == 0 || reflect.DeepEqual(asked, stored))
}

func answersOf(items []result.Item, check, arm string) result.Count {
	var sum result.Count
	for _, item := range items {
		counts, _ := item.AnswersShown.Get(check)
		wanted, _ := counts.Get("wanted")
		shown, _ := counts.Get(arm)
		sum.Total += wanted
		sum.Passed += shown
	}
	return sum
}

func (r *Bench) answered(items []result.Item, p manifest.Pair) result.Ordered[result.Quality] {
	var out result.Ordered[result.Quality]
	for _, check := range r.Answers {
		both := 0
		for _, item := range items {
			shared, _ := item.AnswersShared.Get(check.Name)
			count, _ := shared.Get(versus(p))
			both += count
		}
		if arm := answersOf(items, check.Name, p.Arm); arm.Total > 0 {
			quality := stats.Shown(answersOf(items, check.Name, p.Against), arm, both)
			quality.Wrong = wrongly(items, check.Name, p)
			out.Set(check.Name, quality)
		}
	}
	return out
}
