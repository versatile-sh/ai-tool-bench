package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/parquet"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/usage"
)

const publicSessions = "https://huggingface.co/datasets/nebius/SWE-rebench-leaderboard-trajectories/resolve/ed7fa382d5a6bbdd1524a0fde184f76fc88982e8/data/multilingual_2026_07/train-%05d-of-%05d.parquet"

var publicSessionsSums = []string{
	"9f6f2b18a795380c67ce35f13a4a3a4885f96dd4f4f7241b39c690deeb2438fe",
	"1f14cadb6fd6dc0b1cd11624d666b520998494f56ab763a0ab7287a69839c9ca",
	"87da2f64f7257560af6cffa00e437f36560d8b22e4d551d713617cd3f7fa1cf6",
	"97bea838e0ea9f553abc852ce7d00dfc17de93ddab21e75e51a7f0200f1466e2",
	"fc1dfef9e95b453c0a0fe96b745c66200623ca0a4365053f0bc42e698ce20284",
	"cd6d4e2b9a69a93f1744e050da4a307b3f4861112b9e70f8514b8b57f6cc7f92",
	"8e6f5f0c16def9a04a156b79aa78bf9f827d525be362b13c066e0458a9f2d9ad",
	"c417597e69b38e054963581b5d1e707b55007ab732fec979cda26ff5b8382697",
	"555969d3cc01037da83408a47846443f3dcc60fbb9d3d455f739aec3aec99bb3",
}

func commands(args []string) error {
	set := flag.NewFlagSet("commands", flag.ContinueOnError)
	all := set.Bool("all", false, "print also what too few sessions have to be chosen")
	if err := set.Parse(args); err != nil {
		return err
	}
	counter := usage.NewCounter()
	for i, sum := range publicSessionsSums {
		name := fmt.Sprintf("sessions%d", i)
		spec := result.Input{Kind: "file", URL: fmt.Sprintf(publicSessions, i, len(publicSessionsSums)), SHA256: sum}
		dir, err := inputs.Fetch(context.Background(), name, spec)
		if err != nil {
			return err
		}
		err = parquet.Rows(filepath.Join(dir, name), usage.Fields, func(cell []string) error {
			return counter.Add(usage.Session{Issue: cell[0], Agent: cell[1], Model: cell[2], Trajectory: cell[3]})
		})
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	counts := counter.Counts()
	if !*all {
		counts = counts.Chosen()
	}
	out := json.NewEncoder(os.Stdout)
	out.SetEscapeHTML(false)
	out.SetIndent("", " ")
	return out.Encode(counts)
}
