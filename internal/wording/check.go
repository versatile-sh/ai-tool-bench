package wording

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

//go:embed people.json
var peopleJSON []byte

// People is the spread of real requests that docs/HUMAN-REQUESTS.md describes.
var People = func() (s Spread) {
	if err := json.Unmarshal(peopleJSON, &s); err != nil {
		panic(err)
	}
	return s
}()

// Request is one wording of a job, as requests.toml holds it.
type Request struct {
	ID    string `toml:"id"`
	Style string `toml:"style"`
	Text  string `toml:"text"`
}

const (
	// Fewest is how many wordings a job needs, because run n uses wording n and most plans have five runs.
	Fewest        = 5
	copied        = 0.35
	rareShare     = 0.0005
	kolmogorov999 = 1.95
)

var upperOnly = map[string]bool{"address": true, "pasted": true, "heading": true, "note": true, "list": true, "format": true}

var topical = map[string]bool{"name": true, "file": true, "question": true, "reason": true, "tests": true, "example": true}

// Load reads the requests.toml of every job below a folder.
func Load(folder string) (map[string][]Request, error) {
	files, err := filepath.Glob(filepath.Join(folder, "*", "requests.toml"))
	if err != nil {
		return nil, err
	}
	out := map[string][]Request{}
	for _, file := range files {
		var held struct {
			Request []Request `toml:"request"`
		}
		meta, err := toml.DecodeFile(file, &held)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		if extra := meta.Undecoded(); len(extra) > 0 {
			return nil, fmt.Errorf("%s: unknown field %s", file, extra[0])
		}
		out[filepath.Base(filepath.Dir(file))] = held.Request
	}
	return out, nil
}

// Check returns what makes a set of jobs unlike the requests of real people; without a fault it fits.
// Notes name traits outside of the range that can follow from the topic of the jobs.
func Check(jobs map[string][]Request, wordings int) (bad, notes []string) {
	all, first := []Text{}, []Text{}
	for _, job := range slices.Sorted(maps.Keys(jobs)) {
		texts := []Text{}
		for _, r := range jobs[job] {
			t := Read(r.Text)
			if len(t.Words) == 0 {
				bad = append(bad, fmt.Sprintf("%s/%s: no words", job, r.ID))
				continue
			}
			if string(t.Size()) != r.Style {
				bad = append(bad, fmt.Sprintf("%s/%s: %d words are %q, not %q", job, r.ID, len(t.Words), t.Size(), r.Style))
			}
			texts = append(texts, t)
		}
		bad = append(bad, checkJob(job, jobs[job], texts, wordings)...)
		all = append(all, texts...)
		if len(texts) > 0 {
			first = append(first, texts[len(first)%len(texts)])
		}
	}
	if len(all) == 0 {
		return bad, nil
	}
	more, notes := checkSet(all, first)
	return append(bad, more...), notes
}

func checkJob(job string, requests []Request, texts []Text, wordings int) []string {
	bad, ids := []string{}, map[string]bool{}
	if len(requests) < wordings {
		bad = append(bad, fmt.Sprintf("%s: %d requests, at least %d are needed", job, len(requests), wordings))
	}
	for _, r := range requests {
		if r.ID == "" || ids[r.ID] {
			bad = append(bad, fmt.Sprintf("%s: the id %q is empty or used twice", job, r.ID))
		}
		ids[r.ID] = true
	}
	for i := range texts {
		for j := range i {
			if like := Alike([]Text{texts[i], texts[j]}); like > copied {
				bad = append(bad, fmt.Sprintf("%s: two requests share %.0f%% of their pairs of words: %q", job, 100*like, start(texts[i], 8)))
			}
		}
	}
	return bad
}

func checkSet(all, first []Text) (bad, notes []string) {
	now, n := Measure(all), len(all)
	if far, at := distance(all); far > kolmogorov999/math.Sqrt(float64(n)) {
		bad = append(bad, fmt.Sprintf("length: %.0f%% have at most %d words, and of real requests %.0f%%", 100*shareBelow(all, at), at, 100*peopleBelow(at)))
	}
	for _, m := range Marks {
		least, most := bounds(n, People.Shares[m.ID])
		have := int(math.Round(now.Shares[m.ID] * float64(n)))
		if have > most || (have < least && !upperOnly[m.ID]) {
			says := fmt.Sprintf("%s: %d of %d requests, and a set of real ones has %d to %d", m.Says, have, n, least, most)
			if topical[m.ID] {
				notes = append(notes, says)
			} else {
				bad = append(bad, says)
			}
		}
	}
	d := drawOf(n)
	if have := Openings(all); have < d.Openings {
		bad = append(bad, fmt.Sprintf("first words: %.1f bits of variety, and real requests have at least %.1f", have, d.Openings))
	}
	if have := SameStart(all); have > d.Same {
		bad = append(bad, fmt.Sprintf("first three words: %.0f%% of the requests share them with another one, and of real ones at most %.0f%%", 100*have, 100*d.Same))
	}
	if len(first) >= People.Draws[0].N {
		if have, most := Alike(first), 3*drawOf(len(first)).Alike; have > most {
			bad = append(bad, fmt.Sprintf("requests of different jobs share %.1f%% of their pairs of words, and at most %.1f%% are allowed", 100*have, 100*most))
		}
	}
	return bad, notes
}

func drawOf(n int) Draw {
	d := People.Draws[0]
	for _, next := range People.Draws {
		if next.N <= n {
			d = next
		}
	}
	if n < d.N {
		d.Openings, d.Same, d.Alike = 0, 1, 1
	}
	return d
}

func distance(texts []Text) (far float64, at int) {
	for _, t := range texts {
		for _, words := range []int{len(t.Words) - 1, len(t.Words)} {
			if d := math.Abs(shareBelow(texts, words) - peopleBelow(words)); d > far {
				far, at = d, words
			}
		}
	}
	return far, at
}

func shareBelow(texts []Text, words int) float64 {
	n := 0
	for _, t := range texts {
		if len(t.Words) <= words {
			n++
		}
	}
	return float64(n) / float64(len(texts))
}

func peopleBelow(words int) float64 {
	below := 0
	for p, w := range People.Words {
		if w <= words {
			below = p
		}
	}
	return float64(below) / 100
}

func bounds(n int, share float64) (least, most int) {
	sum, least := 0.0, -1
	for k := range n + 1 {
		a, _ := math.Lgamma(float64(n + 1))
		b, _ := math.Lgamma(float64(k + 1))
		c, _ := math.Lgamma(float64(n - k + 1))
		sum += math.Exp(a - b - c + float64(k)*math.Log(share) + float64(n-k)*math.Log(1-share))
		if least < 0 && sum > rareShare {
			least = k
		}
		if sum >= 1-rareShare {
			return least, k
		}
	}
	return max(least, 0), n
}

// Problem joins the findings of a check into one error, or returns nil.
func Problem(bad []string) error {
	if len(bad) == 0 {
		return nil
	}
	return errors.New(strings.Join(bad, "\n"))
}
