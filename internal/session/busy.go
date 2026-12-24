package session

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/clock"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const (
	mostBusy     = 25.0
	mostWait     = 0.02
	lookAgain    = 10 * time.Second
	lookLasts    = 2 * time.Second
	pressureFile = "/proc/pressure/cpu"
	workFile     = "/proc/stat"
	waitMark     = "aibench wait "
)

const sayWaits = `waits() { while read -r line; do echo "` + waitMark + `$line"; done </sys/fs/cgroup/cpu.pressure; } 2>/dev/null
`

// Wait is how long programs of one container were ready and had no processor. OthersUS counts processors that ran
// programs of somebody else, and AnyUS also those that ran another program of the same container.
type Wait struct {
	OthersUS int64 `json:"others_us"`
	AnyUS    int64 `json:"any_us"`
}

// Computer is how busy this computer is: the share of the last minute, in percent, in which a program waited for a
// processor. A recorder starts a round only below LimitPct.
type Computer struct{ BusyPct, LimitPct float64 }

// Quiet says whether a round could start now.
func (c Computer) Quiet() bool { return c.BusyPct < c.LimitPct }

// LookAtComputer says how busy this computer is; the error says why no time measured on it could be trusted.
func LookAtComputer(ctx context.Context, engine Engine) (Computer, error) {
	now, err := Pressure(ctx)
	if err != nil {
		return Computer{}, err
	}
	return Computer{BusyPct: now, LimitPct: mostBusy}, saysItsWaits(ctx, engine)
}

func saysItsWaits(ctx context.Context, engine Engine) error {
	heard := waits{}
	code, err := engine(ctx, sandbox.Box{}, sayWaits+"waits || :\n", func(_ time.Duration, raw []byte) { heard.hear(raw) })
	if err := must(code, err); err != nil {
		return err
	}
	if len(heard) != 2 {
		return errors.New("a container here cannot say how long it waited for a processor, so no time could be trusted; it needs Linux 5.13 or newer with cgroup v2 and its pressure figures")
	}
	return nil
}

// Pressure returns the share of the last minute, in percent, in which a program of this computer waited for a processor.
func Pressure(context.Context) (float64, error) {
	raw, err := os.ReadFile(pressureFile)
	if err != nil {
		return 0, fmt.Errorf("the load of this computer is unknown, so no time could be trusted: %w", err)
	}
	return lastMinute(string(raw))
}

func lastMinute(text string) (float64, error) {
	line, _, _ := strings.Cut(text, "\n")
	kind, minute, _, err := readPressure(line)
	if err != nil || kind != "some" {
		return 0, fmt.Errorf("%s says %q: %w", pressureFile, line, cmp.Or(err, errors.New("the kind some must come first")))
	}
	return minute, nil
}

func readPressure(line string) (kind string, minute float64, total int64, err error) {
	var ten, five float64
	_, err = fmt.Sscanf(line, "%s avg10=%f avg60=%f avg300=%f total=%d", &kind, &ten, &minute, &five, &total)
	return kind, minute, total, err
}

// WorkOn returns a look at some processors, such as 0,8: how much of two seconds the busiest of them worked, in percent.
// What the other processors of the computer do is not in it.
func WorkOn(processors []string) func(context.Context) (float64, error) {
	return func(ctx context.Context) (float64, error) {
		before, err := os.ReadFile(workFile)
		if err != nil {
			return 0, fmt.Errorf("the work of the processors is unknown: %w", err)
		}
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(lookLasts):
		}
		after, err := os.ReadFile(workFile)
		if err != nil {
			return 0, err
		}
		return busiest(string(before), string(after), processors)
	}
}

func busiest(before, after string, processors []string) (float64, error) {
	most, from, to := 0.0, ticks(before), ticks(after)
	for _, name := range processors {
		all, idle := to[name].all-from[name].all, to[name].idle-from[name].idle
		if all <= 0 {
			return 0, fmt.Errorf("%s says nothing about processor %s", workFile, name)
		}
		most = max(most, 100*float64(all-idle)/float64(all))
	}
	return most, nil
}

type worked struct{ all, idle int64 }

func ticks(text string) map[string]worked {
	const waitingForDisk, guest = 4, 8
	out := map[string]worked{}
	for line := range strings.Lines(text) {
		fields := strings.Fields(line)
		if len(fields) <= guest || !strings.HasPrefix(fields[0], "cpu") {
			continue
		}
		var sum worked
		for i, field := range fields[1 : guest+1] {
			n, err := strconv.ParseInt(field, 10, 64)
			if err != nil {
				return nil
			}
			sum.all += n
			if i+1 == waitingForDisk || i+1 == waitingForDisk+1 {
				sum.idle += n
			}
		}
		out[strings.TrimPrefix(fields[0], "cpu")] = sum
	}
	return out
}

func (r *Recorder) calm(ctx context.Context, look func(context.Context) (float64, error)) (before float64, busy bool, err error) {
	elapsed := clock.Start()
	for told := false; ; told = true {
		now, err := look(ctx)
		if err != nil {
			return 0, false, err
		}
		left := r.LongestWait - elapsed()
		if starts := r.starts(now, told, left); starts || now < mostBusy {
			return now, now >= mostBusy, nil
		}
		select {
		case <-ctx.Done():
			return 0, false, ctx.Err()
		case <-time.After(min(left, cmp.Or(r.LookAgain, lookAgain))):
		}
	}
}

func (r *Recorder) starts(now float64, told bool, left time.Duration) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if now < mostBusy {
		if told || r.gaveUp {
			r.gaveUp = false
			fmt.Fprintln(r.Log, "the computer is quiet again")
		}
		return true
	}
	if r.gaveUp {
		return true
	}
	if !told {
		fmt.Fprintf(r.Log, "the computer is busy (%.0f%%, a round starts below %.0f%%); the next round waits for %s at most\n", now, mostBusy, r.LongestWait)
	}
	if left <= 0 {
		r.gaveUp = true
		fmt.Fprintln(r.Log, "the computer is still busy; from here on rounds start anyway and lose the times of their commands on every side, until it is quiet once")
	}
	return left <= 0
}

type waits map[string]int64

func (w waits) hear(raw []byte) {
	if text, ok := strings.CutPrefix(string(raw), waitMark); ok {
		if kind, _, total, err := readPressure(text); err == nil {
			w[kind] = total
		}
	}
}

func (w waits) until(end waits) *Wait {
	if len(w) != 2 || len(end) != 2 {
		return nil
	}
	return &Wait{OthersUS: end["full"] - w["full"], AnyUS: end["some"] - w["some"]}
}

func (row *Row) waited() bool {
	return slices.ContainsFunc(row.parts(), func(part *Row) bool {
		return part.Wait == nil || float64(part.Wait.OthersUS) > mostWait*1000*float64(part.WallMS)
	})
}

func (row *Row) besideWork() bool {
	return slices.ContainsFunc(row.parts(), func(part *Row) bool { return part.BusyBefore == nil || *part.BusyBefore >= mostBusy })
}

type round struct {
	task         string
	run, attempt int
}

func (row *Row) round() round { return round{row.Task, row.Run, row.Attempt} }

type lostTimes struct {
	model, tools map[round]bool
	rounds       int
}

func untimed(rows []Row) lostTimes {
	out, all := lostTimes{model: map[round]bool{}, tools: map[round]bool{}}, map[round]bool{}
	for i := range rows {
		one := rows[i].round()
		if all[one] = true; rows[i].waited() {
			out.model[one], out.tools[one] = true, true
		}
		if rows[i].besideWork() {
			out.tools[one] = true
		}
	}
	out.rounds = len(all)
	return out
}

func (l lostTimes) every() bool { return len(l.model) == l.rounds }

func (l lostTimes) everyTool() bool { return len(l.tools) == l.rounds }

func (l lostTimes) String() string {
	var out []string
	switch {
	case l.every() && l.rounds > 0:
		return "in every round a session waited for a processor for more than 2% of its time, so no time is published"
	case len(l.model) > 0:
		out = append(out, fmt.Sprintf("all times of %d of %d rounds are left out on every side, because a session waited for a processor for more than 2%% of its time", len(l.model), l.rounds))
	}
	if more := len(l.tools) - len(l.model); more > 0 {
		out = append(out, fmt.Sprintf("the times of commands are left out on every side in %d of %d rounds, because the processors were at work right before", more, l.rounds))
	}
	return strings.Join(out, "; ")
}
