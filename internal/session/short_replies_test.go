package session

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
)

const shortWords = "../../sessions/short-replies-setsuzoku/short-replies.txt"

var shortReplies = map[string]string{"short-replies-questions.toml": "mkcert-path", "short-replies-services.toml": "bus-stops"}

func TestTheShortRepliesPlansHoldWhatTheirPageSays(t *testing.T) {
	page, err := os.ReadFile("../../sessions/short-replies/README.md")
	if err != nil {
		t.Fatal(err)
	}
	words, err := os.ReadFile(shortWords)
	if err != nil || !strings.Contains(string(page), "\n> "+strings.TrimSpace(string(words))+"\n") {
		t.Errorf("the page does not have the words: %v", err)
	}
	fixed := regexp.MustCompile("(?m)^\\| [^|]+ \\| \\[`([^`]+)`\\]\\([^)]+\\) \\| `([0-9a-f]{64})` \\|$").FindAllStringSubmatch(string(page), -1)
	if len(fixed) != 8 {
		t.Fatalf("%d files are fixed", len(fixed))
	}
	for _, row := range fixed {
		raw, err := os.ReadFile(filepath.Join("..", "..", row[1]))
		if sum := sha256.Sum256(raw); err != nil || hex.EncodeToString(sum[:]) != row[2] {
			t.Errorf("%s is not the file that was fixed: %x, %v", row[1], sum, err)
		}
	}
	sessions, dollars := 0, 0.0
	for name := range shortReplies {
		p, err := Load(t.Context(), "../../sessions/"+name, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Arms) != 3 || len(p.Sizes) != 2 || p.arm("caveman").Release != "5.1.0" || len(p.arm("no-tool").Install) > 0 {
			t.Errorf("%s has other sides or sizes", name)
		}
		for _, offer := range p.Offers() {
			if offer.Name == "pilot" {
				continue
			}
			sessions += offer.Sessions
			dollars += offer.MostUSD
		}
	}
	if sessions != 576 || dollars != 100 {
		t.Errorf("%d sessions and at most $%.2f", sessions, dollars)
	}
}

func shortOffline(t *testing.T, name string, usage fakemodel.Usage, jobs ...string) *offline {
	t.Helper()
	p := sessionPlan(t, name)
	queue := []Task{}
	for _, task := range p.Queue {
		for _, id := range jobs {
			if task.ID == id {
				queue = append(queue, task)
			}
		}
	}
	p.Queue = queue
	turns := []fakemodel.Turn{{Usage: usage, Blocks: []fakemodel.Block{bash("ls")}}, {Usage: usage, Blocks: []fakemodel.Block{{Type: "text", Text: "Done."}}}}
	return realClient(t, p, fakemodel.Script{Turns: turns}, nil)
}

func TestTheShortWordsArriveOnceAndOnTheirSideOnly(t *testing.T) {
	raw, err := os.ReadFile(shortWords)
	if err != nil {
		t.Fatal(err)
	}
	words := strings.TrimSpace(string(raw))
	for name, job := range shortReplies {
		t.Run(name, func(t *testing.T) {
			o := shortOffline(t, name, fakemodel.Usage{Input: 9, Output: 4}, job)
			rec := record(t, o.Recorder)
			if len(rec.Comparable()) != 3 {
				t.Fatalf("%d sessions can be compared: %s", len(rec.Comparable()), o.log.String())
			}
			for _, row := range rec.Sessions {
				requests := o.main(row)
				if len(requests) != 2 || row.Reply != "Done." {
					t.Fatalf("%s: %d requests, %+v", row.Arm, len(requests), row)
				}
				saved := unzipped(t, filepath.Join(o.Out, row.Stream))
				if strings.Contains(saved, words) != (row.Arm == "short-replies") {
					t.Errorf("%s: the saved session does not say whether the words arrived", row.Arm)
				}
				for i, request := range requests {
					body, want := string(request.Body), 0
					if row.Arm == "short-replies" {
						want = 1
					}
					if n := strings.Count(body, words); n != want {
						t.Errorf("%s: the words are %d times in request %d", row.Arm, n, i+1)
					}
					if strings.Contains(body, "CAVEMAN MODE ACTIVE") != (row.Arm == "caveman") {
						t.Errorf("%s: the rules of caveman are on the wrong side", row.Arm)
					}
					if row.Arm != "short-replies" && strings.Contains(strings.ToLower(body), "setsuzoku") {
						t.Errorf("%s: it hears of Setsuzoku", row.Arm)
					}
				}
			}
			for _, problem := range o.Plan.Look(rec, o.Size, o.Plan.Sizes["final"], nil).Problems {
				if !strings.HasPrefix(problem, "no-tool did only 0 of") {
					t.Error(problem)
				}
			}
			o.clean(t)
		})
	}
}

func TestAShortRepliesRecordingStopsAndGoesOn(t *testing.T) {
	o := shortOffline(t, "short-replies-questions.toml", fakemodel.Usage{Input: 9, Output: 50_000}, "mkcert-path", "exa-path", "thefuck-path")
	o.Size.MaxTotalUSD = 7
	rec, err := o.Record(t.Context())
	if !errors.Is(err, ErrBudget) || len(rec.Sessions) != 3 || rec.spent() > 7 {
		t.Fatalf("%d sessions, $%.2f, %v", len(rec.Sessions), rec.spent(), err)
	}
	o.Size.MaxTotalUSD = 60
	ctx, stop := context.WithCancel(t.Context())
	busy := o.Busy
	o.Busy = func(ctx context.Context) (float64, error) {
		if len(o.rec.Sessions) >= 6 {
			stop()
		}
		return busy(ctx)
	}
	if _, err = o.Record(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("it was not stopped: %v", err)
	}
	o.Busy = busy
	rec = record(t, o.Recorder)
	seen := map[string]int{}
	for _, row := range rec.Comparable() {
		seen[row.Task+" "+row.Arm]++
	}
	if len(seen) != 9 || len(rec.Comparable()) != 9 || len(rec.Starts) != 3 {
		t.Errorf("%v after %d starts", seen, len(rec.Starts))
	}
	if again := record(t, o.Recorder); len(again.Sessions) != len(rec.Sessions) {
		t.Errorf("a complete recording started %d more sessions", len(again.Sessions)-len(rec.Sessions))
	}
}
