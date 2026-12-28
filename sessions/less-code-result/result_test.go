// Package result_test computes the published numbers of the practice with less code again.
package result_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

const none = "no-sentence"

var sentences = []string{"least-code", "least-code-read", "only-needed", "keep-all"}

type session struct {
	job, request, side, key, check, safe, right string
	price, warm                                 float64
}

type line struct{ job, reader, key, verdict, reason string }

type verdicts struct {
	said  map[string]map[string]string
	lines []line
}

func read(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func table(t *testing.T, name string, width int) [][]string {
	t.Helper()
	_, body, _ := strings.Cut(read(t, name), "\n")
	var out [][]string
	for text := range strings.Lines(body) {
		cells := strings.Split(strings.TrimSuffix(text, "\n"), "\t")
		if len(cells) != width {
			t.Fatalf("%q has %d cells", text, len(cells))
		}
		out = append(out, cells)
	}
	return out
}

func sessions(t *testing.T) []session {
	t.Helper()
	var out []session
	for _, c := range table(t, "sessions.tsv", 10) {
		price, errPrice := strconv.ParseFloat(c[8], 64)
		warm, errWarm := strconv.ParseFloat(c[9], 64)
		if errPrice != nil || errWarm != nil {
			t.Fatal(errPrice, errWarm)
		}
		out = append(out, session{c[0], c[1], c[3], c[4], c[5], c[6], c[7], price, warm})
	}
	return out
}

func readers(t *testing.T) verdicts {
	t.Helper()
	v := verdicts{said: map[string]map[string]string{}}
	for _, c := range table(t, "verdicts.tsv", 8) {
		v.lines = append(v.lines, line{c[0], c[1], c[2], c[3], c[7]})
		if c[1] == "replaced" {
			continue
		}
		if v.said[c[2]] == nil {
			v.said[c[2]] = map[string]string{}
		}
		v.said[c[2]][c[1]] = c[3]
	}
	return v
}

func (v verdicts) final(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, name := range []string{"agent-sessions-passed", "small-start-passed"} {
		var published struct {
			Answers []struct {
				ID    string
				Right bool
			}
		}
		if err := json.Unmarshal([]byte(read(t, "../readings/recorded/"+name+".json")), &published); err != nil {
			t.Fatal(err)
		}
		for _, a := range published.Answers {
			if _, there := out[a.ID]; !there {
				out[a.ID] = word(a.Right)
			}
		}
	}
	for key, by := range v.said {
		out[key] = by["first"]
		if by["first"] != by["second"] {
			if by["third"] == "" {
				t.Errorf("%s: the two differ and no third one decided", key)
			}
			out[key] = by["third"]
		}
	}
	return out
}

func word(right bool) string {
	if right {
		return "right"
	}
	return "wrong"
}

func yes(is bool) string {
	if is {
		return "yes"
	}
	return "no"
}

func TestEverySessionIsRightAsTheReadersSay(t *testing.T) {
	final := readers(t).final(t)
	all := sessions(t)
	if len(all) != 240 {
		t.Fatalf("%d sessions", len(all))
	}
	for _, s := range all {
		want := "-"
		switch {
		case s.job == "fix-decimal" && s.request == "import":
		case s.key == "-":
			want = "no"
		case strings.HasPrefix(s.job, "understand-"):
			want = yes(final[s.key] == "right")
		default:
			want = yes(s.check == "yes" && final[s.key] == "right")
		}
		if s.right != want || want != "-" && s.key != "-" && final[s.key] == "" {
			t.Errorf("%+v should be right: %s", s, want)
		}
	}
}

func typical(all []session, side string, price func(session) float64) float64 {
	sums := map[string]map[string]float64{}
	for _, s := range all {
		if sums[s.job] == nil {
			sums[s.job] = map[string]float64{}
		}
		sums[s.job][s.side] += price(s)
	}
	libraries := map[string][]float64{}
	for job, by := range sums {
		_, library, _ := strings.Cut(job, "-")
		libraries[library] = append(libraries[library], (by[side]-by[none])/(by[side]+by[none]))
	}
	m := 0.0
	for _, changes := range libraries {
		m += mean(changes) / float64(len(libraries))
	}
	return 100 * ((1+m)/(1-m) - 1)
}

func mean(values []float64) float64 {
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

type counted struct {
	right, of, safe, safeOf     int
	typical, warm, total, price float64
}

func count(all []session, side string) counted {
	c := counted{
		typical: typical(all, side, func(s session) float64 { return s.price }),
		warm:    typical(all, side, func(s session) float64 { return s.warm }),
	}
	base := 0.0
	for _, s := range all {
		if s.side == none {
			base += s.price
		}
		if s.side != side {
			continue
		}
		c.price += s.price
		if s.right != "-" {
			c.of++
		}
		if s.right == "yes" {
			c.right++
		}
		if s.safe != "-" {
			c.safeOf++
		}
		if s.safe == "yes" {
			c.safe++
		}
	}
	c.total = 100 * (c.price/base - 1)
	return c
}

func TestTheTableAndTheRuleComeFromTheSessions(t *testing.T) {
	all, page, plan := sessions(t), read(t, "README.md"), read(t, "../less-code/README.md")
	base := count(all, none)
	first := fmt.Sprintf("| `%s` | none | %d of %d | %d of %d | | | |", none, base.right, base.of, base.safe, base.safeOf)
	if !strings.Contains(page, first) {
		t.Errorf("the page does not have %q", first)
	}
	stay := map[string]counted{}
	for _, side := range sentences {
		c := count(all, side)
		_, after, _ := strings.Cut(plan, "| `"+side+"` | ")
		sentence, _, _ := strings.Cut(after, " |")
		row := fmt.Sprintf("| `%s` | %s | %d of %d | %d of %d | %+.1f%% | %+.1f%% | %+.1f%% |", side, sentence, c.right, c.of, c.safe, c.safeOf, c.typical, c.warm, c.total)
		if !strings.Contains(page, row) {
			t.Errorf("the page does not have %q", row)
		}
		if c.right >= base.right && c.safe >= base.safe {
			stay[side] = c
		}
	}
	picked := slices.MinFunc(sentences, func(a, b string) int { return int(1e6 * (stay[a].typical - stay[b].typical)) })
	for side, c := range stay {
		if side != picked && c.typical-stay[picked].typical <= 1 {
			t.Errorf("%s is within 1 point of %s", side, picked)
		}
	}
	saved := -stay[picked].typical
	says := fmt.Sprintf("The sentence that the rule picks, `%s`, made the typical job %.1f%% cheaper", picked, saved)
	if len(stay) != 4 || saved >= 7 || !strings.Contains(page, says) {
		t.Errorf("%d sentences stay in, and the page has to say %q", len(stay), says)
	}
	needed := fmt.Sprintf("**`only-needed` had %d right answers against %d.", stay["only-needed"].right, base.right)
	if !strings.Contains(page, needed) {
		t.Errorf("the page does not have %q", needed)
	}
}

func known(t *testing.T, job string) map[string]bool {
	t.Helper()
	var requests struct {
		Request []struct{ ID, Text string }
	}
	var changes struct {
		Change []struct {
			ID, Request string
			Right       bool
			Retired     string
		}
	}
	folder := "../held-out/coding/1/" + job
	if _, err := toml.DecodeFile("../tasks/"+job+"/requests.toml", &requests); err != nil {
		t.Fatal(err)
	}
	if _, err := toml.DecodeFile(folder+".toml", &changes); err != nil {
		t.Fatal(err)
	}
	asked := map[string]string{}
	for _, r := range requests.Request {
		asked[r.ID] = strings.TrimSpace(r.Text)
	}
	out := map[string]bool{}
	for _, c := range changes.Change {
		if c.Retired != "" {
			continue
		}
		sum := sha256.Sum256([]byte(job + "\x00" + asked[c.Request] + "\x00" + read(t, folder+"/"+c.ID+".patch")))
		out[hex.EncodeToString(sum[:])[:16]] = c.Right
	}
	return out
}

func TestTheReadingIsAsThePageSays(t *testing.T) {
	v, page := readers(t), read(t, "README.md")
	labels, jobs := map[string]map[string]bool{}, map[string]string{}
	final, replaced, inJob := 0, 0, 0
	mixed := map[string]bool{}
	for _, l := range v.lines {
		if !strings.HasPrefix(l.job, "understand-") && labels[l.job] == nil {
			labels[l.job] = known(t, l.job)
		}
		right, isKnown := labels[l.job][l.key]
		if l.reader != "replaced" {
			jobs[l.key] = l.job
		}
		if !isKnown {
			continue
		}
		if l.reader == "replaced" {
			inJob++
			if l.verdict != word(right) {
				replaced++
			}
			continue
		}
		mixed[l.key] = true
		if l.verdict != word(right) {
			final++
		}
	}
	if final != 0 || replaced != 2 || inJob != 8 {
		t.Errorf("known changes: %d misjudged by the final readers, %d of %d by the replaced one", final, replaced, inJob)
	}
	answers, differ := 0, map[string]int{}
	for key, by := range v.said {
		job := jobs[key]
		if strings.HasPrefix(job, "understand-") {
			answers++
			job = "answers"
		}
		if by["first"] != by["second"] {
			differ[job]++
		}
	}
	usual := map[string]bool{}
	for _, l := range v.lines {
		if l.reader == "first" || l.reader == "second" {
			usual[l.job+" "+l.reader] = true
		}
	}
	for _, says := range []string{
		fmt.Sprintf("**%d readers, two for each job, and third readers.**", len(usual)),
		fmt.Sprintf("%d changes with a known verdict were mixed in.", len(mixed)),
		fmt.Sprintf("**The two differed on %d of %d answers,** and on %d change of `fix-decimal`, %d of `fix-bigcache` and %d of `build-busboy`.",
			differ["answers"], answers, differ["fix-decimal"], differ["fix-bigcache"], differ["build-busboy"]),
	} {
		if !strings.Contains(page, says) {
			t.Errorf("the page does not have %q", says)
		}
	}
	if total := differ["answers"] + differ["fix-decimal"] + differ["fix-bigcache"] + differ["build-busboy"]; total != 7 || len(differ) != 4 {
		t.Errorf("the two differed in %v", differ)
	}
}
