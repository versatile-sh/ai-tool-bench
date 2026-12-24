package stats

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func spent(family string, reference, candidate float64, before, after result.Count) Spent {
	return Spent{Family: family, Reference: &reference, Candidate: &candidate, Checks: CountPair{&before, &after}}
}

func TestAFailedRunCostsAndGivesNothing(t *testing.T) {
	got := PerRight([]Spent{spent("", 20, 20, result.Count{Passed: 10, Total: 10}, result.Count{Passed: 8, Total: 10})})
	if *got.Reference != 20 || *got.Candidate != 25 || *got.ChangePct != 25 || got.CI95Pct != nil || got.Verdict != tooFew {
		t.Errorf("got %v and %v, %v, %s", *got.Reference, *got.Candidate, *got.ChangePct, got.Verdict)
	}
}

func TestASideWithoutARightResultHasNoNumber(t *testing.T) {
	var never, once []Spent
	for i := range 8 {
		lucky := result.Count{Total: 5}
		if i == 0 {
			lucky.Passed = 1
		}
		never = append(never, spent("", 10, 1, result.Count{Passed: 5, Total: 5}, result.Count{Total: 5}))
		once = append(once, spent("", 10, 1, result.Count{Passed: 5, Total: 5}, lucky))
	}
	if got := PerRight(never); got.Candidate != nil || *got.Reference != 10 || got.ChangePct != nil || got.Verdict != noRightResult {
		t.Errorf("never right: %+v", got)
	}
	if got := PerRight(once); got.Candidate == nil || *got.Candidate != 40 || got.CI95Pct != nil || got.Verdict != notProven {
		t.Errorf("right in one item only: %+v", got)
	}
	if got := PerRight(nil); got.Verdict != noData {
		t.Errorf("nothing measured: %+v", got)
	}
}

func TestAFamilyIsOnePieceOfEvidencePerRightResult(t *testing.T) {
	right := result.Count{Passed: 1, Total: 1}
	var items []Spent
	for i := range 18 {
		items = append(items, spent(string(rune('a'+i%5)), 100, 50, right, right))
	}
	if got := PerRight(items); got.Independent != 5 || got.N != 18 || got.Verdict != tooFew || *got.ChangePct != -50 {
		t.Errorf("five families: %+v", got)
	}
	items = append(items, spent("f", 100, 50, right, right), Spent{})
	if got := PerRight(items); got.Verdict != lessPerRight || got.Dropped != 1 || *got.CI95Pct != [2]float64{-50, -50} {
		t.Errorf("six families: %+v", got)
	}
}

func TestTheWordPerRightResultFollowsFromTheNumbersShown(t *testing.T) {
	near := 0
	for step := range 1_500 {
		factor, right := 0.9+0.0001*float64(step), result.Count{Passed: 5, Total: 5}
		items := make([]Spent, 8)
		for i := range items {
			size := 10 + float64(i)
			items[i] = spent("", size, factor*size*(1+0.02*float64(i%3)), right, right)
		}
		got, want := PerRight(items), notProven
		if got.CI95Pct[1] < 0 {
			want = lessPerRight
		} else if got.CI95Pct[0] > 0 {
			want = morePerRight
		}
		if got.Verdict != want {
			t.Fatalf("%v is shown as %q, not %q", *got.CI95Pct, got.Verdict, want)
		}
		if got.CI95Pct[0] == 0 || got.CI95Pct[1] == 0 {
			near++
		}
	}
	if near < 10 {
		t.Errorf("only %d ranges are shown to end at zero", near)
	}
}

func TestTheRangePerRightResultKeepsItsPromise(t *testing.T) {
	t.Parallel()
	const trials, runs = 4_000, 5
	for _, items := range []int{12, 20, 40} {
		rng, less, more := rand.New(rand.NewPCG(uint64(items), 6)), 0, 0
		for range trials {
			all := make([]Spent, items)
			for i := range all {
				size, chance := math.Exp(0.8*rng.NormFloat64()), 0.5+0.5*rng.Float64()
				var sides [2]result.Count
				for side := range sides {
					sides[side].Total = runs
					for range runs {
						if rng.Float64() < chance {
							sides[side].Passed++
						}
					}
				}
				all[i] = spent("", size*math.Exp(0.2*rng.NormFloat64()), size*math.Exp(0.2*rng.NormFloat64()), sides[0], sides[1])
			}
			switch PerRight(all).Verdict {
			case lessPerRight:
				less++
			case morePerRight:
				more++
			}
		}
		t.Logf("%d items without a difference: less %.1f%%, more %.1f%%", items, 100*float64(less)/trials, 100*float64(more)/trials)
		if limit := trials*0.025 + 3*math.Sqrt(trials*0.025); float64(less) > limit || float64(more) > limit {
			t.Errorf("%d items: %d less and %d more in %d trials, at most %.0f expected", items, less, more, trials, limit)
		}
	}
}
