//go:build go1.24

package cancel

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/alitto/pond/v2"
)

func stopped(t *testing.T, waiting int) (pond.Pool, int32) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pool := pond.NewPool(1, pond.WithContext(ctx))
	started, release := make(chan struct{}), make(chan struct{})
	var ran atomic.Int32
	if err := pool.Go(func() { close(started); <-release }); err != nil {
		t.Fatal(err)
	}
	<-started
	for range waiting {
		if err := pool.Go(func() { ran.Add(1) }); err != nil {
			t.Fatal(err)
		}
	}
	cancel()
	close(release)
	pool.StopAndWait()
	return pool, ran.Load()
}

func TestWaitingTaskDoesNotRun(t *testing.T) {
	for _, waiting := range []int{1, 20} {
		if _, ran := stopped(t, waiting); ran != 0 {
			t.Errorf("%d of %d waiting tasks ran after the end", ran, waiting)
		}
	}
}

func TestNumbersSaySo(t *testing.T) {
	pool, _ := stopped(t, 3)
	if pool.CanceledTasks() != 3 || pool.CompletedTasks() != 1 || pool.WaitingTasks() != 0 {
		t.Errorf("cancelled %d, completed %d, waiting %d", pool.CanceledTasks(), pool.CompletedTasks(), pool.WaitingTasks())
	}
}

func TestOtherTasksStillRun(t *testing.T) {
	pool := pond.NewPool(4)
	var ran atomic.Int32
	for range 100 {
		if err := pool.Go(func() { ran.Add(1) }); err != nil {
			t.Fatal(err)
		}
	}
	if err := pool.Go(func() { panic("broken") }); err != nil {
		t.Fatal(err)
	}
	pool.StopAndWait()
	if ran.Load() != 100 || pool.FailedTasks() != 1 || pool.CanceledTasks() != 0 {
		t.Errorf("%d of 100 tasks ran, %d failed, %d were cancelled", ran.Load(), pool.FailedTasks(), pool.CanceledTasks())
	}
	if err := pool.Go(func() {}); err == nil {
		t.Error("a stopped pool takes a task")
	}
}
