package session

import (
	"context"
	"errors"
	"io"
	"os"
)

// Rehearse installs every side for one job, as before a session, and starts no agent. So a job that cannot begin costs nothing.
func (r *Recorder) Rehearse(ctx context.Context, task Task) (err error) {
	if r.temp, err = os.MkdirTemp("", "aibench-rehearse-"); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(r.temp)) }()
	if r.Log == nil {
		r.Log = io.Discard
	}
	r.rec, r.inputs, r.seeds = &Recording{}, map[string]string{}, map[string]start{}
	seed, err := r.seed(ctx, task)
	if err != nil {
		return err
	}
	for _, arm := range r.Plan.Arms {
		if err := r.install(ctx, &cell{task: task, arm: arm, owner: arm.Name, run: 1, attempt: 1}, seed.dir); err != nil {
			return err
		}
	}
	return nil
}
