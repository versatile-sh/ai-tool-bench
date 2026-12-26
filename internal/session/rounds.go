package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/clock"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

var errStopped = errors.New("no other round starts")

type turn struct {
	task Task
	run  int
}

func (r *Recorder) turns() []turn {
	out := []turn{}
	for _, tasks := range r.Plan.stages(r.Size) {
		for run := 1; run <= r.Size.mostRuns(); run++ {
			for _, task := range tasks {
				if run <= r.Size.RunsFor(task.ID) {
					out = append(out, turn{task, run})
				}
			}
		}
	}
	return out
}

func (r *Recorder) rounds(ctx context.Context) error {
	places := r.Places
	if len(places) == 0 {
		places = make([][]string, len(r.Plan.Arms))
	}
	r.free, r.failed, r.preparing, r.running = make(chan []string, len(places)), nil, 0, 0
	for _, place := range places {
		r.free <- place
	}
	var begun sync.WaitGroup
	for _, next := range r.turns() {
		r.mu.Lock()
		cells := r.block(next.task, next.run)
		r.mu.Unlock()
		if len(cells) == 0 {
			continue
		}
		if err := r.reserve(ctx, cells); err != nil {
			r.fail(err)
			break
		}
		begun.Go(func() { r.round(ctx, cells) })
	}
	begun.Wait()
	if r.cut() {
		r.fail(ErrGate)
	}
	return errors.Join(r.failed...)
}

func (r *Recorder) reserve(ctx context.Context, cells []*cell) error {
	mine := [][]string{}
	for len(mine) < len(cells) || (!r.covers(cells) && len(mine) < cap(r.free)) {
		select {
		case place := <-r.free:
			mine = append(mine, place)
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	for _, place := range mine[len(cells):] {
		r.free <- place
	}
	covered := r.covers(cells)
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case len(r.failed) > 0:
		return errStopped
	case !covered:
		return fmt.Errorf("%w: at list price $%.2f are used, $%.2f could follow, the limit is $%.2f", ErrBudget, r.rec.spent(), r.most(cells), r.Size.MaxTotalUSD)
	}
	for i, c := range cells {
		c.task.place, c.task.together = mine[i], slices.Concat(mine[:len(cells)]...)
	}
	r.preparing += sessionsOf(cells)
	return nil
}

func sessionsOf(cells []*cell) int { return len(cells) * cells[0].task.sessions() }

func (r *Recorder) covers(cells []*cell) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.rec.spent()+float64(r.preparing)*r.Plan.MaxSessionUSD+r.most(cells) <= r.Size.MaxTotalUSD
}

func (r *Recorder) hold(sessions int) {
	r.running += sessions
	r.rec.ReservedUSD = float64(r.running) * r.Plan.MaxSessionUSD
}

func (r *Recorder) round(ctx context.Context, cells []*cell) {
	err := r.ready(ctx, cells)
	r.mu.Lock()
	r.preparing -= sessionsOf(cells)
	if err == nil {
		r.hold(sessionsOf(cells))
		err = r.rec.save(r.guard, r.file())
	}
	r.mu.Unlock()
	if err != nil {
		r.fail(err)
		for _, c := range cells {
			r.free <- c.task.place
		}
		return
	}
	since, elapsed := r.Now().UTC().Format(time.RFC3339), clock.Start()
	starts := make([]chan struct{}, len(cells)+1)
	for i := range starts {
		starts[i] = make(chan struct{})
	}
	close(starts[0])
	var wait sync.WaitGroup
	for _, c := range cells {
		wait.Go(func() {
			defer func() { r.free <- c.task.place }()
			<-starts[c.order-1]
			c.delay, c.since = elapsed(), since
			close(starts[c.order])
			row, err := r.session(ctx, c)
			if err != nil {
				if r.fail(err); r.cut() {
					r.mu.Lock()
					r.hold(-c.task.sessions())
					r.mu.Unlock()
				}
				return
			}
			row.StartDelayMS = c.delay.Milliseconds()
			stop, err := r.ended(row, cells)
			r.fail(stop, err, os.RemoveAll(c.work))
		})
	}
	wait.Wait()
}

func (r *Recorder) ready(ctx context.Context, cells []*cell) error {
	seed, err := r.seed(ctx, cells[0].task)
	if err != nil {
		return err
	}
	for _, c := range cells {
		c.task.base = seed.base
	}
	if err := r.each(cells, func(c *cell) error { return r.install(ctx, c, seed.dir) }); err != nil {
		return err
	}
	before, busy, err := r.calm(ctx, r.look(cells))
	for _, c := range cells {
		c.before, c.busy = before, busy
	}
	return err
}

func (r *Recorder) look(cells []*cell) func(context.Context) (float64, error) {
	if len(r.Places) == 0 {
		return r.Busy
	}
	names := []string{}
	for _, c := range cells {
		names = append(names, c.task.place...)
	}
	if r.workOn != nil {
		return r.workOn(names)
	}
	return WorkOn(names)
}

func (r *Recorder) ended(row Row, cells []*cell) (stop, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rec.Sessions = append(r.rec.Sessions, row)
	if r.gate != nil {
		r.rec.Starts[len(r.rec.Starts)-1].Refused = r.gate.Refused()
	}
	if err := r.rec.price(r.Plan); err != nil {
		fmt.Fprintln(r.Log, err)
	}
	r.hold(-cells[0].task.sessions())
	fmt.Fprintf(r.Log, "%s %s run %d: %s, %s, %.1f s, $%.4f\n", row.Task, row.Arm, row.Run, row.Status, row.verdict(), float64(row.WallMS)/1000, row.charged())
	r.rec.closeBlock(cells)
	if stop = row.stops(); stop == nil && r.rec.allFailed(cells) {
		stop = ErrAPI
	}
	return stop, r.rec.save(r.guard, r.file())
}

func (r *Recorder) cut() bool {
	select {
	case <-r.gone:
		return true
	default:
		return false
	}
}

func (r *Recorder) fail(errs ...error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, err := range errs {
		if r.cut() && errors.Is(err, context.Canceled) {
			err = ErrGate
		}
		if err != nil && !errors.Is(err, errStopped) && !errors.Is(errors.Join(r.failed...), err) {
			r.failed = append(r.failed, err)
		}
	}
}

func (r *Recorder) each(cells []*cell, do func(*cell) error) error {
	failed := make([]error, len(cells))
	var wait sync.WaitGroup
	for i, c := range cells {
		wait.Go(func() { failed[i] = do(c) })
	}
	wait.Wait()
	return errors.Join(failed...)
}

func (r *Recorder) on(place []string) Engine {
	return func(ctx context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
		box.Processors = place
		return r.Engine(ctx, box, command, line)
	}
}

func once[T any](r *Recorder, made map[string]T, key string, create func() (T, error)) (T, error) {
	done, err, _ := r.making.Do(fmt.Sprintf("%T %s", made, key), func() (any, error) {
		r.mu.Lock()
		old, known := made[key]
		r.mu.Unlock()
		if known {
			return old, nil
		}
		fresh, err := create()
		if err != nil {
			return nil, err
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		made[key] = fresh
		return fresh, nil
	})
	out, _ := done.(T)
	return out, err
}

func (row *Row) stops() error {
	var stop error
	for _, part := range row.parts() {
		switch {
		case part.Status == OtherModel:
			return ErrModel
		case part.Status == RateLimit || paidExtra(part.PlanLimit):
			stop = ErrLimit
		}
	}
	return stop
}

func (row *Row) refused() bool {
	return slices.ContainsFunc(row.parts(), func(part *Row) bool { return part.Status == RateLimit || part.Status == APIError })
}

func (row *Row) verdict() string {
	switch {
	case row.unjudged():
		return "not judged yet"
	case row.NotJudged:
		return "not judged, because the request can be understood in two ways"
	case row.Unclear != "":
		return "unclear until somebody reads it"
	case row.Passed:
		return "passed"
	}
	return "not passed"
}

func paidExtra(limit json.RawMessage) bool {
	var said struct {
		Extra bool `json:"isUsingOverage"`
	}
	return json.Unmarshal(limit, &said) == nil && said.Extra
}
