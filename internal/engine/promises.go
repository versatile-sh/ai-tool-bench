package engine

import (
	"context"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

func (r *Bench) keepPromises(ctx context.Context, item manifest.Item, out *row) error {
	for _, p := range r.Promises {
		if !p.Asks() || !r.concerns(p, item, out) {
			continue
		}
		original, short := out.text(r.Baseline()), out.text(p.Arm)
		named := commandsIn(p, short)
		if len(named) == 0 || (p.Check == manifest.BroughtBack && len(missing(item.Facts, original, short)) == 0) {
			continue
		}
		first, _ := out.Commands.Get(p.Arm)
		text, _, err := r.stable(ctx, job{command: "{ " + first + "\n} >/dev/null 2>&1\n" + strings.Join(named, "\n"), sorted: item.SortLines})
		if err != nil {
			return err
		}
		out.returned.Set(p.Name, text)
	}
	r.judgePromises(item, out)
	return nil
}

func (r *Bench) judgePromises(item manifest.Item, out *row) {
	out.Promises = nil
	for _, p := range r.Promises {
		if !r.concerns(p, item, out) {
			continue
		}
		if kept, asked := r.keeps(p, item, out); asked {
			out.Promises.Set(p.Name, kept)
		}
	}
}

func (r *Bench) keeps(p manifest.Promise, item manifest.Item, out *row) (kept, asked bool) {
	original, short := out.text(r.Baseline()), out.text(p.Arm)
	back, returned := out.returned.Get(p.Name)
	switch p.Check {
	case manifest.SameExit:
		return !r.otherExit(out, p.Arm), true
	case manifest.NotLonger:
		return len(short) <= len(original), true
	case manifest.Announced:
		return p.Note.MatchString(short), len(missing(item.Facts, original, short)) > 0
	case manifest.BroughtBack:
		unseen := missing(item.Facts, original, short)
		return !slices.ContainsFunc(unseen, func(f fact) bool { return !f.visible(back) }), returned
	case manifest.Identical:
		return back == original, returned
	default:
		kinds := slices.DeleteFunc(slices.Clone(item.Facts), func(k manifest.Kind) bool { return !slices.Contains(p.Kinds, k.Name) })
		return len(missing(kinds, original, short)) == 0, len(kinds) > 0
	}
}

func (r *Bench) concerns(p manifest.Promise, item manifest.Item, out *row) bool {
	if p.Except[item.ID] != "" || (len(p.Groups) > 0 && !slices.Contains(p.Groups, item.Group)) {
		return false
	}
	answer, asked := out.HookAnswers.Get(p.Arm)
	return !asked || answer != ""
}

func (r *Bench) otherExit(out *row, arm string) bool {
	expected, _ := out.ExitCodes.Get(r.Baseline())
	code, _ := out.ExitCodes.Get(arm)
	return code != expected
}

func (r *Bench) crashed(out *row, arm string) bool {
	expected, _ := out.ExitCodes.Get(r.Baseline())
	return expected == 0 && r.otherExit(out, arm)
}

func (out *row) readReturned(texts Evidence) (whole bool, err error) {
	whole = true
	for i := range out.Returned {
		text, known, err := texts.read(&out.Returned[i].Value, out.closed)
		if err != nil {
			return false, err
		}
		out.returned.Set(out.Returned[i].Key, text)
		whole = whole && known
	}
	return whole, nil
}

func (out *row) text(arm string) string {
	text, _ := out.texts.Get(arm)
	return text
}

func commandsIn(p manifest.Promise, text string) []string {
	var named []string
	for _, command := range p.Note.FindAllString(text, -1) {
		if command += p.Suffix; !slices.Contains(named, command) {
			named = append(named, command)
		}
	}
	return named
}

func missing(kinds []manifest.Kind, original, text string) []fact {
	var unseen []fact
	for _, kind := range kinds {
		for _, f := range extract(kind.Pattern, original) {
			if !f.visible(text) {
				unseen = append(unseen, f)
			}
		}
	}
	return unseen
}

func (r *Bench) promised(items []result.Item) []result.Promised {
	var all []result.Promised
	for _, p := range r.Promises {
		one := result.Promised{Promise: p.Promise, Broken: []string{}}
		for _, item := range items {
			kept, asked := item.Promises.Get(p.Name)
			if !asked {
				continue
			}
			one.Total++
			if kept {
				one.Passed++
			} else {
				one.Broken = append(one.Broken, item.ID)
			}
		}
		all = append(all, one)
	}
	return all
}

func (r *Bench) addPromises(out *result.Ordered[result.Quality], items []result.Item, p manifest.Pair) {
	for _, one := range r.promised(items) {
		if one.Arm != p.Arm || p.Against != r.Baseline() || one.Total == 0 {
			continue
		}
		kept := stats.Shown(result.Count{Passed: one.Total, Total: one.Total}, one.Count, one.Passed)
		kept.Reference.Promise, kept.Candidate.Promise = true, true
		out.Set(one.Name, kept)
	}
}

func withoutCounts(all []result.Promised) []result.Promised {
	var specs []result.Promised
	for _, one := range all {
		specs = append(specs, result.Promised{Promise: one.Promise})
	}
	return specs
}
