package session

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	mostPriceGap = 0.01
	nearlyAll    = 0.95
)

// Look is what a recording shows about itself before anybody reads its results.
type Look struct {
	Sessions   int
	Comparable int
	// Expected is the number of comparable sessions that the size asks for.
	Expected int
	MeanUSD  float64
	// AtMean is what a larger size would count at this mean, and MostUSD where that size stops.
	AtMean, MostUSD float64
	// Problems are reasons not to go on; Notes only need to be known.
	Problems []string
	Notes    []string
}

// Read opens a finished or stopped recording of this plan; another plan or another model is an error.
func (p *Plan) Read(dir string) (*Recording, error) {
	now, err := p.prints()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, sessionsFile)
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("nothing is recorded in %s; when the recording has another folder, name it with --out", dir)
	}
	if err != nil {
		return nil, err
	}
	rec, err := parseRecording(raw, p.Part, now, false)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if rec.Model != p.Model {
		return nil, fmt.Errorf("%s was recorded with %s, not with %s", path, rec.Model, p.Model)
	}
	streams := p.readStreams(rec, dir)
	_, left := rec.renew(p, dir)
	err = errors.Join(rec.oneVersion(), left, streams, p.judgeFacts(rec, dir))
	p.findLibraries(rec)
	return rec, err
}

func (r *Recording) oneVersion() error {
	first := map[string]Versions{}
	for i := range r.Sessions {
		if !r.Sessions[i].SameTime {
			continue
		}
		for _, row := range r.Sessions[i].parts() {
			side := row.Arm + "/" + row.Side
			if known, ok := first[side]; ok && known != row.Versions {
				return fmt.Errorf("%s ran as %v and as %v", row.Arm, known, row.Versions)
			}
			first[side] = row.Versions
		}
	}
	return nil
}

// Look checks a recording of one size; next is the size that would continue it. shell names the arms whose tool must
// have changed some output of a command, or have loaded its skill, and no other arm may have changed one.
func (p *Plan) Look(rec *Recording, size, next Size, shell []string) Look {
	out := Look{Sessions: len(rec.Sessions), MostUSD: next.MaxTotalUSD}
	stop := func(format string, args ...any) { out.Problems = append(out.Problems, fmt.Sprintf(format, args...)) }
	for _, task := range p.Work(size) {
		for run := 1; run <= size.RunsFor(task.ID); run++ {
			out.Expected += len(p.Arms)
			if _, done := rec.blocks(task.ID, run); !done {
				stop("%s, run %d: not every side has a usable session", task.ID, run)
			}
		}
	}
	if len(rec.Sessions) == 0 {
		return out
	}
	total, right, rows, unclear, open, online := 0.0, 0, 0, 0, 0, 0
	changed, asked, ran, loaded, skilled := map[string]int{}, map[string]int{}, map[string]int{}, rec.loaded(), map[string]bool{}
	for i := range rec.Sessions {
		first := &rec.Sessions[i]
		total += first.charged()
		commands, _, hidden := first.asked()
		if online += min(1, len(commands)); hidden {
			stop("%s: a command named the place where the hidden checks are public", first.folder())
		}
		for kind, times := range commands {
			asked[kind] += times
		}
		if !first.SameTime {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: left out, %s %s", first.folder(), first.Status, first.Detail))
			continue
		}
		if loaded[first.round()] {
			if first.Arm == p.baseline() {
				out.Notes = append(out.Notes, fmt.Sprintf("%s, run %d: left out on every side, because a side loaded the library of the job from the internet", first.Task, first.Run))
			}
			continue
		}
		out.Comparable++
		open += first.Open
		switch {
		case first.Unclear != "":
			unclear++
		case first.Arm == p.baseline():
			rows++
			if first.Correct {
				right++
			}
		}
		for _, row := range first.parts() {
			changed[row.Arm] += row.RewrittenChars
			ran[row.Arm] += row.used()
			skilled[row.Arm] = skilled[row.Arm] || row.Started != nil && *row.Started
			out.Problems = append(out.Problems, p.wrong(row)...)
		}
	}
	if unclear > 0 {
		out.Notes = append(out.Notes, fmt.Sprintf("the check could not judge %d sessions of all sides together; two readers do it before the recording is published", unclear))
	}
	if open > 0 {
		out.Notes = append(out.Notes, fmt.Sprintf("the judge could not decide about %d lines in the answers of all sides together; a reader does it before the recording is published", open))
	}
	if c := rec.deciding(); p.Judge != "" && float64(c.Right) >= nearlyAll*float64(c.Of) && c.Of > 0 {
		out.Notes = append(out.Notes, fmt.Sprintf("all sides together got %d of %d points in %q, so hardly anything is left that one side could do better", c.Right, c.Of, c.Name))
	}
	if c := rec.deciding(); size.TooEasyPct > 0 && 100*float64(c.Right) > size.TooEasyPct*float64(c.Of) {
		stop("all sides together got %d of %d points in %q, more than %g of 100: the jobs are too easy to tell the sides apart", c.Right, c.Of, c.Name, size.TooEasyPct)
	}
	if online > 0 {
		out.Notes = append(out.Notes, fmt.Sprintf("%d of %d sessions asked the internet: %s", online, len(rec.Sessions), kinds(asked)))
	}
	if found := p.foundAll(rec.Comparable()); found != "" {
		out.Notes = append(out.Notes, found+" Somebody had asked the same words shortly before, so wait an hour after a trial.")
	}
	if lost := untimed(rec.Comparable()); len(lost.tools) > 0 {
		out.Notes = append(out.Notes, "the computer was busy: "+lost.String())
	}
	for _, arm := range p.Arms {
		switch hooked := slices.Contains(shell, arm.Name) && arm.Program == ""; {
		case arm.Skill != "" && !skilled[arm.Name]:
			stop("%s never loaded its skill", arm.Name)
		case arm.Program != "" && ran[arm.Name] == 0:
			stop("%s never used its program %s", arm.Name, arm.Program)
		case hooked && arm.Skill == "" && changed[arm.Name] == 0:
			stop("%s never changed the output of a command", arm.Name)
		case !hooked && changed[arm.Name] > 0:
			stop("a hook changed the output of commands on the side %s", arm.Name)
		}
	}
	if p.Judge == "" && 3*right < 2*rows {
		stop("%s did only %d of %d jobs right: read the check.txt of the others", p.baseline(), right, rows)
	}
	out.MeanUSD = total / float64(len(rec.Sessions))
	out.AtMean = out.MeanUSD * float64(p.pairs(next)*len(p.Arms))
	if out.AtMean > next.MaxTotalUSD {
		stop("at $%.3f for each session the next size needs $%.0f and would stop at $%.0f", out.MeanUSD, out.AtMean, next.MaxTotalUSD)
	}
	return out
}

func (r *Recording) deciding() (all Count) {
	for _, row := range r.Comparable() {
		if len(row.Counts) > 0 {
			all = Count{Name: row.Counts[0].Name, Right: all.Right + row.Counts[0].Right, Of: all.Of + row.Counts[0].Of}
		}
	}
	return all
}

func (p *Plan) baseline() string {
	return p.Arms[slices.IndexFunc(p.Arms, func(a Arm) bool { return a.Role == "baseline" })].Name
}

func (p *Plan) wrong(row *Row) []string {
	var out []string
	stop := func(format string, args ...any) {
		out = append(out, row.folder()+": "+fmt.Sprintf(format, args...))
	}
	if row.Status != Ended {
		stop("%s %s", row.Status, row.Detail)
	}
	if row.CheckBroken != "" {
		stop("%s", row.CheckBroken)
	}
	if slices.ContainsFunc(row.Answered, func(model string) bool { return model != p.Model }) || len(row.Answered) == 0 {
		stop("answered by %q", strings.Join(row.Answered, ", "))
	}
	if row.CostUSD == nil || row.ReportedCostUSD == nil {
		stop("a price is missing")
	} else if math.Abs(*row.CostUSD-*row.ReportedCostUSD) > mostPriceGap**row.ReportedCostUSD {
		stop("we count $%.4f and the agent counts $%.4f", *row.CostUSD, *row.ReportedCostUSD)
	}
	if err := row.sameAsRequests(); err != nil {
		stop("%v", err)
	}
	return out
}

// Err is nil when nothing speaks against going on.
func (l Look) Err() error {
	if len(l.Problems) == 0 {
		return nil
	}
	return errors.New("do not go on: " + strings.Join(l.Problems, "\n  "))
}
