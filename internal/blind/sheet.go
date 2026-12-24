package blind

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"html/template"
	"slices"
	"strings"
)

//go:embed sheet.html
var page string

const (
	assumedWordsPerMinute = 200
	partForUnusualAnswers = "**Also true"
	fewestAnswersToOneJob = 3
)

// Key holds the known verdicts for one sheet; whoever judges must not see it.
type Key struct {
	Answers []Marked `json:"answers"`
}

// Marked is the known verdict about the answer with this number on the sheet.
type Marked struct {
	Number int    `json:"number"`
	ID     string `json:"id"`
	Job    string `json:"job"`
	Right  bool   `json:"right"`
	// Outside says that somebody wrote the answer on purpose. The readers decided about the others.
	Outside bool `json:"outside"`
}

// Verdicts returns what is known, by number: for the answers from outside, or for those of the recordings.
func (k Key) Verdicts(outside bool) map[int]bool {
	out := map[int]bool{}
	for _, m := range k.Answers {
		if m.Outside == outside {
			out[m.Number] = m.Right
		}
	}
	return out
}

// Draw takes the same number of answers to each of a few jobs, so that a person reads what is true once for all of them.
// The pools give a job in turn. Jobs with a wrong answer come first, and how many wrong ones a job shows differs.
func Draw(pools [][]Answer, jobs, each int, seed string) (drawn []Answer, err error) {
	if each < fewestAnswersToOneJob {
		return nil, errors.New("too few answers to each job, a person would guess how many are wrong")
	}
	waiting := make([][][]Answer, len(pools))
	for i, pool := range pools {
		waiting[i] = shown(pool, each, seed)
	}
	for left := jobs; left > 0; {
		before := left
		for i, list := range waiting {
			if len(list) > 0 && left > 0 {
				drawn, waiting[i], left = append(drawn, list[0]...), list[1:], left-1
			}
		}
		if left == before {
			break
		}
	}
	return drawn, nil
}

func shown(pool []Answer, each int, seed string) (out [][]Answer) {
	jobs, seen := map[string][]Answer{}, map[string]bool{}
	for _, a := range pool {
		if !seen[a.ID()] {
			seen[a.ID()] = true
			jobs[a.Job] = append(jobs[a.Job], a)
		}
	}
	for job, all := range jobs {
		slices.SortFunc(all, func(a, b Answer) int { return cmp.Compare(lot(seed, a.ID()), lot(seed, b.ID())) })
		wrong := take(all, false, 1+int(lot(seed, job)[0])%(each-2))
		some := slices.Concat(wrong, take(all, true, each-len(wrong)))
		if len(some) < each {
			continue
		}
		slices.SortFunc(some, func(a, b Answer) int { return cmp.Compare(lot(seed, a.ID()), lot(seed, b.ID())) })
		out = append(out, some)
	}
	slices.SortFunc(out, func(a, b []Answer) int {
		first, second := slices.ContainsFunc(a, refused), slices.ContainsFunc(b, refused)
		if first != second {
			if first {
				return -1
			}
			return 1
		}
		return cmp.Compare(lot(seed, a[0].Job), lot(seed, b[0].Job))
	})
	return out
}

func refused(a Answer) bool { return !a.Passed }

func lot(seed, name string) string {
	sum := sha256.Sum256([]byte(seed + name))
	return string(sum[:])
}

func take(all []Answer, right bool, n int) []Answer {
	recorded, outside := []Answer{}, []Answer{}
	for _, a := range all {
		switch {
		case a.Passed != right:
		case a.Outside:
			outside = append(outside, a)
		default:
			recorded = append(recorded, a)
		}
	}
	if right && n > 1 && len(outside) > 0 && len(recorded) >= n {
		recorded = recorded[:n-1]
	}
	list := slices.Concat(recorded, outside)
	return list[:min(n, len(list))]
}

type question struct {
	Must, More string
	Answers    []numbered
}

type numbered struct {
	Answer

	Number int
}

var plain = strings.NewReplacer("**", "", "`", "")

func questions(drawn []Answer) (out []question) {
	for i, a := range drawn {
		if i == 0 || a.Job != drawn[i-1].Job {
			must, more, _ := strings.Cut(a.Truth, partForUnusualAnswers)
			if more != "" {
				more = partForUnusualAnswers + more
			}
			out = append(out, question{Must: strings.TrimSpace(plain.Replace(must)), More: strings.TrimSpace(plain.Replace(more))})
		}
		last := &out[len(out)-1]
		last.Answers = append(last.Answers, numbered{a, i + 1})
	}
	return out
}

// Words counts what a person reads for one answer: the request and the answer itself.
func (a Answer) Words() int { return len(strings.Fields(a.Asked)) + len(strings.Fields(a.Text)) }

// Minutes estimates how long a person reads a sheet with these answers.
func Minutes(drawn []Answer) int {
	words := 0
	for _, q := range questions(drawn) {
		words += len(strings.Fields(q.Must))
		for _, a := range q.Answers {
			words += a.Words()
		}
	}
	return (words + assumedWordsPerMinute - 1) / assumedWordsPerMinute
}

// Sheet returns the page that a person fills in, and the key that stays with us.
func Sheet(drawn []Answer) (sheet []byte, key Key, err error) {
	t, err := template.New("sheet").Parse(page)
	if err != nil {
		return nil, Key{}, err
	}
	names := []byte{}
	for i, a := range drawn {
		key.Answers = append(key.Answers, Marked{i + 1, a.ID(), a.Job, a.Passed, a.Outside})
		names = append(names, a.ID()...)
	}
	sum := sha256.Sum256(names)
	var out bytes.Buffer
	err = t.Execute(&out, struct {
		Name            string
		Answers, Length int
		Questions       []question
	}{hex.EncodeToString(sum[:8]), len(drawn), Minutes(drawn), questions(drawn)})
	return out.Bytes(), key, err
}
