package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

type conclusion struct{ side, against, about, word string }

type way struct {
	name   string
	said   map[string]conclusion
	rights map[string]passes
}

type wayFile struct {
	Conclusions int       `json:"conclusions"`
	Depend      int       `json:"depend"`
	Ways        []wayRows `json:"ways"`
}

type wayRows struct {
	Way         string   `json:"way"`
	Comparisons []wayRow `json:"comparisons"`
}

type wayRow struct {
	Side    string `json:"side"`
	Against string `json:"against"`
	Price   string `json:"price"`
	Right   string `json:"right"`
	With    int    `json:"with"`
	Without int    `json:"without"`
}

const (
	priceVerdict = "metrics, cost in dollars, verdict"
	rightQuality = "right and safe"
	rightVerdict = "outcomes, " + rightQuality + ", verdict"
)

func (w way) rows() wayRows {
	out := wayRows{Way: w.name}
	for _, name := range slices.Sorted(maps.Keys(w.said)) {
		if is := w.said[name]; is.about == rightVerdict {
			at := is.side + "\x00" + is.against + "\x00"
			out.Comparisons = append(out.Comparisons, wayRow{
				Side: is.side, Against: is.against, Price: w.said[at+priceVerdict].word, Right: is.word,
				With: w.rights[is.side+"\x00"+rightQuality].Passed, Without: w.rights[is.against+"\x00"+rightQuality].Passed,
			})
		}
	}
	return out
}

func ways(args []string, out io.Writer) error {
	set := flag.NewFlagSet("ways", flag.ContinueOnError)
	names := set.Bool("names", false, "list the sides, their right sessions and every conclusion that differs")
	file := set.String("out", "", "a file for the verdicts about price and right jobs in every way")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() < 2 {
		return errors.New("use: evals ways [-names] <main result> <name>=<result of another way>, one for each way")
	}
	all := []way{}
	for i, arg := range set.Args() {
		name, from, named := strings.Cut(arg, "=")
		if !named {
			name, from = fmt.Sprintf("way %d", i+1), arg
			if i == 0 {
				name = "main"
			}
		}
		one, err := conclusions(from)
		if err != nil {
			return err
		}
		if one.name = name; i > 0 && !one.fits(all[0]) {
			return fmt.Errorf("%s does not have the sides and conclusions of the main result", name)
		}
		all = append(all, one)
	}
	main, others := all[0], all[1:]
	differ := map[string][]string{}
	for _, name := range slices.Sorted(maps.Keys(main.said)) {
		for _, other := range others {
			if other.said[name].word != main.said[name].word {
				differ[name] = append(differ[name], other.name+": "+other.said[name].word)
			}
		}
	}
	if *file != "" {
		made := wayFile{Conclusions: len(main.said), Depend: len(differ)}
		for _, one := range all {
			made.Ways = append(made.Ways, one.rows())
		}
		raw, err := result.JSON(made)
		if err != nil {
			return err
		}
		if err := os.WriteFile(*file, raw, 0o644); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "%d conclusions, %d of them depend on the way to count\n", len(main.said), len(differ))
	for _, other := range others {
		n := 0
		for name, is := range main.said {
			if other.said[name].word != is.word {
				n++
			}
		}
		fmt.Fprintf(out, "%s: %d\n", other.name, n)
	}
	if !*names {
		return nil
	}
	fmt.Fprint(out, "\n| Side | Quality | Of | Right |")
	for _, other := range others {
		fmt.Fprintf(out, " %s |", other.name)
	}
	fmt.Fprintf(out, "\n| --- | --- | ---: | ---: |%s\n", strings.Repeat(" ---: |", len(others)))
	for _, name := range slices.Sorted(maps.Keys(main.rights)) {
		side, quality, _ := strings.Cut(name, "\x00")
		fmt.Fprintf(out, "| `%s` | %s | %d | %d |", side, quality, main.rights[name].Total, main.rights[name].Passed)
		for _, other := range others {
			fmt.Fprintf(out, " %d |", other.rights[name].Passed)
		}
		fmt.Fprintln(out)
	}
	if len(differ) == 0 {
		return nil
	}
	fmt.Fprint(out, "\n| Side | Against | About | Main count | Other ways |\n| --- | --- | --- | --- | --- |\n")
	for _, name := range slices.Sorted(maps.Keys(differ)) {
		is := main.said[name]
		fmt.Fprintf(out, "| `%s` | `%s` | %s | %s | %s |\n", is.side, is.against, is.about, is.word, strings.Join(differ[name], "; "))
	}
	return nil
}

func (w way) fits(main way) bool {
	return slices.Equal(slices.Sorted(maps.Keys(w.said)), slices.Sorted(maps.Keys(main.said))) &&
		slices.Equal(slices.Sorted(maps.Keys(w.rights)), slices.Sorted(maps.Keys(main.rights)))
}

type passes struct{ Passed, Total int }

func conclusions(file string) (out way, err error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return out, err
	}
	var is struct {
		Comparisons []map[string]any
		Standings   []struct {
			Arm     string
			Quality map[string]passes
		}
	}
	if err := json.Unmarshal(raw, &is); err != nil {
		return out, fmt.Errorf("%s: %w", file, err)
	}
	out.said, out.rights = map[string]conclusion{}, map[string]passes{}
	for _, one := range is.Comparisons {
		side, _ := one["arm"].(string)
		against, _ := one["against"].(string)
		verdicts(one, nil, func(about, word string) {
			out.said[strings.Join([]string{side, against, about}, "\x00")] = conclusion{side, against, about, word}
		})
	}
	for _, one := range is.Standings {
		for name, count := range one.Quality {
			out.rights[one.Arm+"\x00"+name] = count
		}
	}
	if len(out.said) == 0 || len(out.rights) == 0 {
		return out, fmt.Errorf("%s has no conclusion", file)
	}
	return out, nil
}

func verdicts(value any, at []string, found func(about, word string)) {
	inside, ok := value.(map[string]any)
	if !ok {
		return
	}
	for key, one := range inside {
		if word, ok := one.(string); ok && (key == "verdict" || key == "state" || key == "withheld") {
			found(strings.Join(append(slices.Clone(at), key), ", "), word)
		}
		verdicts(one, append(slices.Clone(at), strings.ReplaceAll(key, "_", " ")), found)
	}
}
