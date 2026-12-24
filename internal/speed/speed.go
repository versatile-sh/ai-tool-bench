// Package speed times the commands of an executed case inside one container.
package speed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/engine"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// Rounds is how often each command is timed after one round that only warms up.
const Rounds = 15

const (
	timer   = "aibench_timer"
	longest = 30 * time.Minute
)

// Plan is what the timer inside the container reads.
type Plan struct {
	Rounds int    `json:"rounds"`
	Items  []Item `json:"items"`
}

// Item is one item with the command of each arm.
type Item struct {
	ID       string                 `json:"id"`
	Family   string                 `json:"family,omitempty"`
	Commands result.Ordered[string] `json:"commands"`
}

// Recording is a file that a case can read as a list of sessions.
type Recording struct {
	About    About    `json:"about"`
	Sessions []Sample `json:"sessions"`
}

// About describes the machine and its load, the mean number of busy programs in the last minute.
// No command can be seen using less memory than MemoryFloorKiB.
type About struct {
	Rounds         int     `json:"rounds"`
	Processor      string  `json:"processor"`
	Kernel         string  `json:"kernel"`
	MemoryFloorKiB int64   `json:"memory_floor_kib"`
	Processors     int     `json:"processors"`
	LoadBefore     float64 `json:"load_before"`
	LoadAfter      float64 `json:"load_after"`
}

// Sample is one timed command: wall time, processor time and peak memory.
type Sample struct {
	Item    string  `json:"item"`
	Family  string  `json:"family,omitempty"`
	Arm     string  `json:"arm"`
	Round   int     `json:"round"`
	WallMs  float64 `json:"wall_ms"`
	CPUMs   float64 `json:"cpu_ms"`
	PeakKiB int64   `json:"peak_kib"`
	Exit    int     `json:"exit"`
}

// Record times a case; root is the folder of this repository, where the timer is built from.
func Record(ctx context.Context, root string, c manifest.Case) (Recording, error) {
	if c.Source.Evidence != manifest.Executed {
		return Recording{}, errors.New("only an executed case can be timed")
	}
	folder, err := os.MkdirTemp("", "aibench-timer-")
	if err != nil {
		return Recording{}, err
	}
	defer func() { _ = os.RemoveAll(folder) }()
	if err := build(ctx, root, filepath.Join(folder, "timer")); err != nil {
		return Recording{}, err
	}
	if err := os.Chmod(folder, 0o755); err != nil {
		return Recording{}, err
	}
	bench, err := engine.Open(ctx, c)
	if err != nil {
		return Recording{}, err
	}
	box := bench.Box()
	box.Inputs[timer], box.Timeout = folder, longest

	plan := Plan{Rounds: Rounds}
	for _, item := range c.Items {
		commands, _, err := bench.Commands(ctx, item)
		if err != nil {
			return Recording{}, fmt.Errorf("%s: %w", item.ID, err)
		}
		plan.Items = append(plan.Items, Item{ID: item.ID, Family: item.Family, Commands: withHooks(c, item, commands)})
	}
	request, err := json.Marshal(plan)
	if err != nil {
		return Recording{}, err
	}
	text, code, err := box.Run(ctx, "exec /inputs/"+timer+"/timer", string(request))
	if err != nil {
		return Recording{}, err
	}
	var out Recording
	if err := json.Unmarshal([]byte(text), &out); err != nil || code != 0 {
		return Recording{}, fmt.Errorf("timing failed (exit %d): %.300s", code, text)
	}
	return out, errors.Join(quiet(out.About), trust(c, out.Sessions))
}

func withHooks(c manifest.Case, item manifest.Item, commands result.Ordered[string]) result.Ordered[string] {
	asked := c.Commands(item)
	for _, arm := range c.Arms {
		if arm.Hook == "" {
			continue
		}
		question, _ := asked.Get(arm.Name)
		answer, _ := commands.Get(arm.Name)
		commands.Set(arm.Name, arm.Hook+" '"+strings.ReplaceAll(question, "'", `'\''`)+"' >/dev/null 2>&1\n"+answer)
	}
	return commands
}

func quiet(a About) error {
	if most := float64(a.Processors) / 4; a.Processors == 0 || a.LoadBefore > most || a.LoadAfter > most+1 {
		return fmt.Errorf("the computer is too busy to time anything: load %.1f before and %.1f after, on %d processors", a.LoadBefore, a.LoadAfter, a.Processors)
	}
	return nil
}

func trust(c manifest.Case, samples []Sample) error {
	works := map[string]bool{}
	for _, s := range samples {
		if s.Arm == c.Baseline() && s.Exit == 0 {
			works[s.Item] = true
		}
	}
	for _, s := range samples {
		if s.Exit != 0 && works[s.Item] {
			return fmt.Errorf("%s: %s failed (exit %d), and a crash is always fast", s.Item, s.Arm, s.Exit)
		}
	}
	return nil
}

func build(ctx context.Context, root, target string) error {
	cmd := exec.CommandContext(ctx, "go", "build", "-trimpath", "-ldflags=-s -w", "-o", target, "./cmd/aibench-timer")
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "GOOS=linux", "GOARCH=amd64", "GOAMD64=v1", "CGO_ENABLED=0", "GOFLAGS=")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("build the timer: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
