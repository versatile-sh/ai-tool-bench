// Command reading hands the reports of a recording to readers who do not know the side, and joins what they decide.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const (
	planName = "plan.toml"
	planFile = "sessions/skills/code-review-and-quality/" + planName
	usage    = `use: reading write [-plan <file>] -out <new folder> [-all] <folder of a recording>
     reading join  [-plan <file>] -out <new folder> [-all] -date <day> -first <model>=<folder> -second <model>=<folder> [-third <model>=<folder>] <folder of a recording>`
)

type bench struct {
	plan string
	test string
	// whole names the recording of a plan that has no parts.
	whole string
	say   io.Writer
	fetch session.Fetch
}

func main() {
	b := bench{plan: planFile, say: os.Stdout, fetch: inputs.Fetch}
	if err := b.run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "reading:", err)
		os.Exit(1)
	}
}

func (b bench) run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	set := flag.NewFlagSet(args[0], flag.ContinueOnError)
	set.SetOutput(b.say)
	out := set.String("out", "", "a new folder for the files of one reader; join writes there what the third one has to decide")
	set.StringVar(&b.plan, "plan", b.plan, "the plan of the reviews; its jobs and READING.md are beside it, or in the folder that has its name")
	all := set.Bool("all", false, "take every report that the program placed by itself, and not only 100 of them")
	date := set.String("date", "", "the day of the readings, such as 2026-12-24")
	given := map[string]*string{}
	for _, name := range order {
		given[name] = set.String(name, "", "the "+name+" reader, as model=folder")
	}
	if err := set.Parse(args[1:]); err != nil {
		return err
	}
	if set.NArg() != 1 || *out == "" {
		return errors.New(usage)
	}
	b.test = strings.TrimSuffix(b.plan, ".toml")
	b.whole = filepath.Base(b.test)
	if filepath.Base(b.plan) == planName {
		b.test, b.whole = filepath.Dir(b.plan), ""
	}
	part, lines, err := b.gather(set.Arg(0), *all)
	if err != nil {
		return err
	}
	switch args[0] {
	case "write":
		return b.hand(ctx, *out, lines, func(line) string { return "" })
	case "join":
		j, folders := joined{Part: part, Readers: map[string]string{}, Date: *date, All: *all}, map[string]string{}
		for name, reader := range given {
			if model, dir, ok := strings.Cut(*reader, "="); ok {
				j.Readers[name], folders[name] = model, dir
			}
		}
		apart, both, err := b.join(&j, folders, lines)
		if err != nil {
			return err
		}
		if len(apart) > 0 {
			return b.hand(ctx, *out, apart, both)
		}
		return b.write(&j)
	}
	return errors.New(usage)
}
