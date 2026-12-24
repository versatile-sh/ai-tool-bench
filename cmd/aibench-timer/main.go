// Command aibench-timer runs inside the container and times each command of a plan read from standard input.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/versatile-sh/bench-engine/port"
	"github.com/versatile-sh/bench-engine/process"

	"github.com/versatile-sh/ai-tool-bench/internal/speed"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	var plan speed.Plan
	if err := json.NewDecoder(os.Stdin).Decode(&plan); err != nil {
		return fmt.Errorf("read the plan: %w", err)
	}
	before := load()
	runner := process.Runner{Now: time.Now}
	samples, err := speed.Measure(ctx, plan, runner)
	if err != nil {
		return err
	}
	floor, err := runner.Run(ctx, port.Request{Argv: []string{"true"}})
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(speed.Recording{
		About: speed.About{
			Rounds: plan.Rounds, Processor: processor(), Kernel: kernel(), MemoryFloorKiB: floor.MaxRSSKiB,
			Processors: processors(), LoadBefore: before, LoadAfter: load(),
		},
		Sessions: samples,
	})
}

func processor() string {
	raw, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return ""
	}
	for line := range strings.Lines(string(raw)) {
		if name, value, _ := strings.Cut(line, ":"); strings.TrimSpace(name) == "model name" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func processors() int {
	raw, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return 0
	}
	count := 0
	for line := range strings.Lines(string(raw)) {
		if strings.HasPrefix(line, "processor") {
			count++
		}
	}
	return count
}

func load() float64 {
	raw, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return math.Inf(1)
	}
	first, _, _ := strings.Cut(string(raw), " ")
	value, err := strconv.ParseFloat(first, 64)
	if err != nil {
		return math.Inf(1)
	}
	return value
}

func kernel() string {
	raw, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil {
		return ""
	}
	version, _, _ := strings.Cut(strings.TrimSpace(string(raw)), "-")
	return version
}
