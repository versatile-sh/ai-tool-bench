// Command recount recomputes the published numbers of the benchmark without using its engine.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/audit"
)

func main() {
	os.Exit(recount(context.Background(), os.Args[1:], audit.LoadCounters, os.Stdout, os.Stderr))
}

type loader func(ctx context.Context, cache string) (audit.Counters, error)

func recount(ctx context.Context, arguments []string, load loader, out, problems io.Writer) int {
	flags := flag.NewFlagSet("recount", flag.ContinueOnError)
	flags.SetOutput(problems)
	verbose := flags.Bool("v", false, "print exact values and why some values cannot be checked")
	cache := flags.String("cache", ".cache", "folder for the two vocabulary files")
	flags.Usage = func() {
		fmt.Fprintln(problems, "usage: recount [-v] [-cache folder] repository")
		flags.PrintDefaults()
	}
	if err := flags.Parse(arguments); err != nil || flags.NArg() != 1 {
		if err == nil {
			flags.Usage()
		}
		return 2
	}
	counters, err := load(ctx, *cache)
	if err != nil {
		fmt.Fprintln(problems, "recount:", err)
		return 2
	}
	different, err := auditAll(flags.Arg(0), counters, *verbose, out)
	if err != nil {
		fmt.Fprintln(problems, "recount:", err)
		return 2
	}
	if different > 0 {
		return 1
	}
	return 0
}

func auditAll(root string, counters audit.Counters, verbose bool, out io.Writer) (int, error) {
	reports, err := audit.All(root, counters)
	if err != nil {
		return 0, err
	}
	different := 0
	for _, report := range reports {
		different += len(report.Differences)
		show(out, report, verbose)
	}
	return different, nil
}

func show(out io.Writer, report *audit.Report, verbose bool) {
	fmt.Fprintf(out, "%-24s %5d checked, %5d matched, %3d different, %4d not checkable\n",
		report.Case, report.Checked, report.Checked-len(report.Differences), len(report.Differences), report.Unchecked)
	for _, difference := range report.Differences {
		fmt.Fprintln(out, "  different:", difference)
	}
	if !verbose {
		return
	}
	reasons := make([]string, 0, len(report.Reasons))
	for reason, count := range report.Reasons {
		reasons = append(reasons, fmt.Sprintf("  not checkable: %d because %s", count, reason))
	}
	slices.Sort(reasons)
	for _, line := range reasons {
		fmt.Fprintln(out, line)
	}
	for _, exact := range report.Exact {
		fmt.Fprintln(out, "  exact:", exact)
	}
}
