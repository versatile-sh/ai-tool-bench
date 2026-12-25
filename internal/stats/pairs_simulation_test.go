//go:build simulation

package stats

import (
	"encoding/json"
	"flag"
	"fmt"
	"hash/fnv"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

var resume = flag.Bool("resume", false, "with -update: keep the cells that an interrupted run had finished")

const (
	pairsStart = "<!-- pairs:start -->"
	intervals  = "../../docs/INTERVALS.md"
	simulated  = "testdata/simulated.json"

	everyCell    = 10
	allowed      = 0.1
	pairTrials   = 10_000
	savingTrials = 4_000
	shapeTrials  = 20_000
	likeProject  = 0.15
	likeJob      = 0.20
	alike1       = 0.05
	different    = 0.15
	steady       = 0.15
	unsteady     = 0.35
	failedCost   = 0.30

	smallestInUse = 0.01
)

type tally [2]float64

func (n tally) share() float64 {
	if n[1] == 0 {
		return 0
	}
	return 100 * n[0] / n[1]
}

func hits(of int, counted ...int) []tally {
	out := make([]tally, len(counted))
	for i, n := range counted {
		out[i] = tally{float64(n), float64(of)}
	}
	return out
}

type cells struct {
	mu          sync.Mutex
	kept, fresh map[string][]tally
	turn        map[string]int
	missing     []string
}

func openCells(t *testing.T) *cells {
	t.Helper()
	c := &cells{kept: map[string][]tally{}, fresh: map[string][]tally{}, turn: map[string]int{}}
	if *update && !*resume {
		return c
	}
	raw, err := os.ReadFile(simulated)
	if *resume && os.IsNotExist(err) {
		return c
	}
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &c.kept); err != nil {
		t.Fatal(err)
	}
	return c
}

func (c *cells) add(t *testing.T, table, name string, compute func(*rand.Rand) []tally) {
	t.Helper()
	key, turn := table+": "+name, c.turn[table]
	c.turn[table]++
	if _, known := c.kept[key]; *update && known || !*update && turn%everyCell > 0 {
		return
	}
	t.Run(key, func(t *testing.T) {
		t.Parallel()
		start := fnv.New64a()
		fmt.Fprint(start, key)
		got := compute(rand.New(rand.NewPCG(start.Sum64(), seed)))
		c.mu.Lock()
		defer c.mu.Unlock()
		c.fresh[key] = got
		if *update {
			c.write(t)
			return
		}
		for i, was := range c.kept[key] {
			if i >= len(got) || math.Abs(was.share()-got[i].share()) > allowed {
				t.Errorf("number %d: %v is kept, and this code gives %v", i, was, got)
			}
		}
	})
}

func (c *cells) all() map[string][]tally {
	all := maps.Clone(c.kept)
	maps.Copy(all, c.fresh)
	return all
}

func (c *cells) write(t *testing.T) {
	t.Helper()
	all, lines := c.all(), []string{}
	for _, key := range slices.Sorted(maps.Keys(all)) {
		name, err := json.Marshal(key)
		if err != nil {
			t.Error(err)
		}
		values, err := json.Marshal(all[key])
		if err != nil {
			t.Error(err)
		}
		lines = append(lines, " "+string(name)+": "+string(values))
	}
	if err := os.WriteFile(simulated, []byte("{\n"+strings.Join(lines, ",\n")+"\n}\n"), 0o600); err != nil {
		t.Error(err)
	}
}

func (c *cells) at(table, name string, i int) float64 {
	found, ok := c.fresh[table+": "+name]
	if kept, was := c.kept[table+": "+name]; was {
		found, ok = kept, true
	}
	if !ok || i >= len(found) {
		c.missing = append(c.missing, table+": "+name)
		return 0
	}
	return found[i].share()
}

type recordingPlan struct{ first, last [][]int }

func times(projects int, runs ...int) [][]int {
	out := make([][]int, projects)
	for i := range out {
		out[i] = runs
	}
	return out
}

func count(projects [][]int) (jobs, pairs int) {
	for _, runs := range projects {
		jobs += len(runs)
		for _, n := range runs {
			pairs += n
		}
	}
	return jobs, pairs
}

func (p recordingPlan) name() string {
	jobs, pairs := count(p.last)
	return fmt.Sprintf("%d projects, %d jobs, %d pairs", len(p.last), jobs, pairs)
}

func (p recordingPlan) both() string {
	jobs, pairs := count(p.last)
	_, first := count(p.first)
	return fmt.Sprintf("%d projects, %d jobs, %d then %d pairs", len(p.last), jobs, first, pairs)
}

func plansInUse() []recordingPlan {
	return []recordingPlan{
		{append(times(9, 1, 1, 1), times(7, 1, 1)...), append(times(9, 3, 3, 3), times(7, 5, 4)...)},
		{append(times(7, 1, 1, 1, 1, 1), times(8, 1, 1, 1, 1)...), append(times(7, 2, 2, 2, 2, 2), times(8, 2, 2, 2, 2)...)},
		{times(13, 5), times(13, 10)},
		{times(13, 4), times(13, 10)},
		{times(11, 5), times(11, 10)},
	}
}

func finals(plans []recordingPlan) (out []recordingPlan) {
	seen := map[string]bool{}
	for _, p := range plans {
		if key := fmt.Sprint(p.last); !seen[key] {
			seen[key] = true
			out = append(out, p)
		}
	}
	return out
}

func gammaDraw(r *rand.Rand, k float64) float64 {
	if k < 1 {
		return gammaDraw(r, k+1) * math.Pow(r.Float64(), 1/k)
	}
	d := k - 1.0/3
	c := 1 / math.Sqrt(9*d)
	for {
		x := r.NormFloat64()
		v := math.Pow(1+c*x, 3)
		if v > 0 && math.Log(r.Float64()) < x*x/2+d-d*v+d*math.Log(v) {
			return d * v
		}
	}
}

func shareAround(r *rand.Rand, center, likeness float64) float64 {
	center = min(0.9999, max(0.0001, center))
	size := 1/likeness - 1
	a, b := gammaDraw(r, center*size), gammaDraw(r, (1-center)*size)
	if a+b == 0 {
		return center
	}
	return a / (a + b)
}

type fastRule struct {
	reach map[int]float64
	ends  map[[3]int][2]float64
}

func newFastRule() *fastRule { return &fastRule{map[int]float64{}, map[[3]int][2]float64{}} }

func (f *fastRule) around(values []float64) (low, high float64) {
	n := len(values)
	if f.reach[n] == 0 {
		f.reach[n] = StudentT(halfConfidence, float64(n-1))
	}
	center, spread := meanAndError(values)
	return 100 * (center - f.reach[n]*spread), 100 * (center + f.reach[n]*spread)
}

func (f *fastRule) hull(pairs, wins, losses int, jobs, projects []float64) (low, high float64) {
	key := [3]int{pairs, wins, losses}
	ends, seen := f.ends[key]
	if !seen {
		ends[0], ends[1] = tango(pairs, wins, losses)
		f.ends[key] = ends
	}
	jobLow, jobHigh := f.around(jobs)
	projectLow, projectHigh := f.around(projects)
	return min(ends[0], jobLow, projectLow), max(ends[1], jobHigh, projectHigh)
}

func fastEnds(values []float64) [2]float64 {
	unmoved := stillBalances(smallestInUse)
	_, spread := meanAndError(values)
	if ends := decide(values, unmoved, "lower", seed, resamples/10).ends; min(math.Abs(ends[0]), math.Abs(ends[1])) > 300*spread {
		return ends
	}
	return decide(values, unmoved, "lower", seed, resamples).ends
}

func fastSaving(values []float64, limit float64) (chance float64, proven bool) {
	votes := stillBalances(smallestInUse).votes(values)
	up, down, _ := directions(votes)
	chance = SignTest(down, up)
	if down < up || !below(chance, limit) || !below(SignedRank(votes), significant) {
		return chance, false
	}
	return chance, fastEnds(values)[1] < 0
}

type look struct {
	pairs, wins, losses   int
	jobs, projects, price []float64

	held, worse, saves bool
}

const (
	noLoss     = "nothing is lost"
	halfLoss   = "every job loses 5 points"
	evenLoss   = "every job loses 10 points"
	oneKind    = "one kind of job in ten always fails"
	oneProject = "one kind of project in ten always fails"
)

func record(r *rand.Rand, f *fastRule, p recordingPlan, right float64, world string) (looks [2]look, loss float64) {
	jobs, _ := count(p.last)
	for l, planned := range p.last {
		share, effect, bad := shareAround(r, right, likeProject), different*r.NormFloat64(), r.Float64() < 0.1/right
		var changed, paid [2]float64
		for k, last := range planned {
			base, price, lost := shareAround(r, share, likeJob), effect+different*r.NormFloat64(), 0.0
			switch {
			case world == halfLoss:
				lost = 0.05 / right
			case world == evenLoss:
				lost = 0.1 / right
			case world == oneKind && r.Float64() < 0.1/right, world == oneProject && bad:
				lost = 1
			}
			loss += base * lost / float64(jobs)
			change, cost := 0, 0.0
			for run := 1; run <= last; run++ {
				before, after := r.Float64() < base, r.Float64() < base*(1-lost)
				change += b2i(after) - b2i(before)
				cost += price + unsteady*(r.NormFloat64()-r.NormFloat64())
				if world == noLoss {
					cost += failedCost * float64(b2i(before)-b2i(after))
				}
				for i, until := range [2]int{p.first[l][k], last} {
					if run <= until {
						looks[i].wins += b2i(after && !before)
						looks[i].losses += b2i(before && !after)
					}
					if run == until {
						looks[i].pairs += until
						looks[i].jobs = append(looks[i].jobs, float64(change)/float64(until))
						changed[i] += float64(change) / float64(until*len(planned))
						paid[i] += cost / float64(until*len(planned))
					}
				}
			}
		}
		for i := range looks {
			looks[i].projects, looks[i].price = append(looks[i].projects, changed[i]), append(looks[i].price, paid[i])
		}
	}
	for i := range looks {
		l := &looks[i]
		low, high := f.hull(l.pairs, l.wins, l.losses, l.jobs, l.projects)
		up, down, _ := directions(l.price)
		l.worse = round(high, 1) < 0 && below(McNemar(l.losses, l.wins), EachLook)
		l.held = round(low, 1) > -MarginPoints && (round(high, 1) >= 0 || below(McNemar(l.wins, l.losses), significant) && l.wins > l.losses)
		l.saves = down > up && below(SignTest(down, up), EachLook)
	}
	return looks, loss
}

func sizeRows() (sizes, steps string) {
	for _, p := range plansInUse() {
		jobs, last := count(p.last)
		_, first := count(p.first)
		sizes += fmt.Sprintf("| %d | %d | %d | %d |\n", len(p.last), jobs, first, last)
	}
	for n := FewestItems; n <= 16; n++ {
		steps += fmt.Sprintf("| %d", n)
		for _, level := range []float64{EachLook, EachLook / 2, EachLook / 3, significant / 9} {
			if wins := winsNeeded(n, level); wins > 0 {
				steps += fmt.Sprintf(" | %d", wins)
			} else {
				steps += " | not possible"
			}
		}
		steps += " |\n"
	}
	return sizes, steps
}

func paidByProject(r *rand.Rand, projects [][]int, saved, between, within float64) []float64 {
	return paidAtEachLook(r, recordingPlan{projects, projects}, -saved, between, within)[1]
}

func paidAtEachLook(r *rand.Rand, p recordingPlan, change, between, within float64) (looks [2][]float64) {
	looks = [2][]float64{make([]float64, len(p.last)), make([]float64, len(p.last))}
	for l, planned := range p.last {
		project := math.Log1p(change) + between*r.NormFloat64()
		for k, last := range planned {
			effect, reference, candidate := project+between*r.NormFloat64(), 0.0, 0.0
			for run := 1; run <= last; run++ {
				reference += math.Exp(within * r.NormFloat64())
				candidate += math.Exp(effect + within*r.NormFloat64())
				for i, until := range [2]int{p.first[l][k], last} {
					if run == until {
						looks[i][l] += balance(reference, candidate) / float64(len(planned))
					}
				}
			}
		}
	}
	return looks
}

type stage struct {
	name     string
	projects [][]int
}

func stages() (out []stage) {
	seen := map[string]bool{}
	for _, p := range plansInUse() {
		_, pairs := count(p.first)
		for _, s := range []stage{{p.name(), p.last}, {fmt.Sprintf("its first part, %d pairs", pairs), p.first}} {
			if key := fmt.Sprint(s.projects); !seen[key] {
				seen[key] = true
				out = append(out, s)
			}
		}
	}
	return out
}

type world struct {
	name            string
	between, within float64
}

func worlds() []world {
	return []world{{"alike and steady", alike1, steady}, {"different and unsteady", different, unsteady}, {"alike and unsteady", alike1, unsteady}, {"different and steady", different, steady}}
}

func savings() []float64 { return []float64{0.10, 0.20, 0.30} }

func savingCell(s stage, w world, saved float64) string {
	return fmt.Sprintf("%s, %s, saves %.0f%%", s.name, w.name, 100*saved)
}

func savingCells(t *testing.T, c *cells) {
	t.Helper()
	for i, s := range stages() {
		for j, w := range worlds() {
			for v, saved := range savings() {
				if j > 1 && (i > 0 || v != 1) {
					continue
				}
				c.add(t, "saving", savingCell(s, w, saved), func(r *rand.Rand) []tally {
					found := [2]int{}
					for range savingTrials {
						chance, proven := fastSaving(paidByProject(r, s.projects, saved, w.between, w.within), EachLook)
						found[0] += b2i(proven)
						found[1] += b2i(proven && below(3*chance, EachLook))
					}
					return hits(savingTrials, found[:]...)
				})
			}
		}
	}
}

func savingRows(c *cells) (one, three string, middle [2]float64) {
	for q, rows := range []*string{&one, &three} {
		for _, s := range stages() {
			*rows += "| " + s.name
			for _, w := range worlds()[:2] {
				for _, saved := range savings() {
					*rows += fmt.Sprintf(" | %.0f", c.at("saving", savingCell(s, w, saved), q))
				}
			}
			*rows += " |\n"
		}
	}
	for i, w := range worlds()[2:] {
		middle[i] = c.at("saving", savingCell(stages()[0], w, savings()[1]), 0)
	}
	return one, three, middle
}

func heldPlans() []recordingPlan {
	return append([]recordingPlan{{times(10, 1), times(10, 5)}, {times(50, 1), times(50, 1)}}, finals(plansInUse())...)
}

func losses() []string  { return []string{noLoss, halfLoss, evenLoss, oneKind, oneProject} }
func rights() []float64 { return []float64{0.95, 0.90, 0.80} }

func heldCell(p recordingPlan, loss string, right float64) string {
	return fmt.Sprintf("%s, %s, %.0f%% right", p.name(), loss, 100*right)
}

func heldCells(t *testing.T, c *cells) {
	t.Helper()
	for _, p := range heldPlans() {
		for _, loss := range losses() {
			for _, right := range rights() {
				c.add(t, "held", heldCell(p, loss, right), func(r *rand.Rand) []tally {
					f, said, wrong := newFastRule(), 0, 0
					for range pairTrials {
						looks, lost := record(r, f, p, right, loss)
						said += b2i(looks[1].held)
						wrong += b2i(looks[1].held && lost >= 0.1)
					}
					return hits(pairTrials, said, wrong)
				})
			}
		}
	}
}

type heldTables struct {
	right, wrong         string
	fifty                float64
	usual, hard          [2]float64
	halfLost, away, same float64
}

func heldRows(t *testing.T, c *cells) heldTables {
	t.Helper()
	out := heldTables{usual: [2]float64{100, 0}, hard: [2]float64{100, 0}}
	for i, p := range heldPlans() {
		inUse := i > 1
		out.right += "| " + p.name()
		for j, right := range rights() {
			said := c.at("held", heldCell(p, noLoss, right), 0)
			out.right += fmt.Sprintf(" | %.0f", said)
			switch {
			case j == 1 && inUse:
				out.usual = [2]float64{min(out.usual[0], said), max(out.usual[1], said)}
			case j == 1:
				out.fifty = max(out.fifty, said)
			case j == 2 && inUse:
				out.hard = [2]float64{min(out.hard[0], said), max(out.hard[1], said)}
			}
		}
		out.right += " |\n"
		out.wrong += "| " + p.name()
		for j, loss := range losses()[1:] {
			highest := 0.0
			for _, right := range rights() {
				highest = max(highest, c.at("held", heldCell(p, loss, right), 0))
				if inUse {
					out.same = max(out.same, c.at("held", heldCell(p, loss, right), 1))
				}
			}
			out.wrong += fmt.Sprintf(" | %.1f", highest)
			switch {
			case loss == evenLoss && highest > 2.5:
				t.Errorf("%s: a loss in every job is called held in %.1f%%", p.name(), highest)
			case j == 0 && inUse:
				out.halfLost = max(out.halfLost, highest)
			case j > 1 && inUse:
				out.away = max(out.away, highest)
			}
		}
		out.wrong += " |\n"
	}
	return out
}

func TestTheFastRuleOfTheSimulationIsTheRuleInUse(t *testing.T) {
	r, f, sizes := rand.New(rand.NewPCG(3, 4)), newFastRule(), stages()
	seen := map[string]int{}
	for trial := range 3_000 {
		var runs []Judged
		var paid []Used
		var byJob, byProject []float64
		wins, losses, pairs, saved := 0, 0, 0, 0.3*r.Float64()
		for l, planned := range sizes[trial%len(sizes)].projects {
			project := 0.0
			for k, count := range planned {
				right, change, name := shareAround(r, 0.93, 0.3), 0, fmt.Sprint(l, "/", k)
				for range count {
					before, after := r.Float64() < right, r.Float64() < right
					runs = append(runs, Judged{name, fmt.Sprint(l), &before, &after})
					reference, candidate := math.Exp(steady*r.NormFloat64()), (1-saved)*math.Exp(steady*r.NormFloat64())
					paid = append(paid, Used{name, fmt.Sprint(l), &reference, &candidate})
					change += b2i(after) - b2i(before)
					wins, losses, pairs = wins+b2i(after && !before), losses+b2i(before && !after), pairs+1
				}
				byJob = append(byJob, float64(change)/float64(count))
				project += float64(change) / float64(count*len(planned))
			}
			byProject = append(byProject, project)
		}
		slow := OutcomeOfPairs(runs, MarginPoints)
		low, high := f.hull(pairs, wins, losses, byJob, byProject)
		low, high = round(max(-100, low), 1), round(min(100, high), 1)
		if low != slow.CI95Points[0] || high != slow.CI95Points[1] {
			t.Fatalf("fast %v to %v, slow %+v", low, high, slow)
		}
		luck := !below(McNemar(losses, wins), significant)
		if worse, held := high < 0 && !luck, low > -MarginPoints && (high >= 0 || low > 0 && !luck); worse != (slow.Verdict == result.QualityWorse) || held != (slow.Verdict == result.QualityHeld || slow.Verdict == result.QualityBetter) {
			t.Fatalf("fast %v to %v, slow %+v", low, high, slow)
		}
		seen[slow.Verdict]++
		if trial%10 > 0 && trial%19 > 0 {
			continue
		}
		values, _, _, _ := byFamily(paid)
		whole := CompareRuns(paid, "lower", smallestInUse, false)
		if _, proven := fastSaving(values, significant); proven != (whole.Verdict == improves) {
			t.Fatalf("fast %v, slow %+v", proven, whole)
		}
		seen["amount "+whole.Verdict]++
	}
	if seen[result.QualityHeld] < 200 || seen[result.QualityNotProven] < 200 || seen["amount "+improves] < 50 || seen["amount "+notProven] < 50 {
		t.Errorf("one side was hardly tried: %v", seen)
	}
}

func lookCells(t *testing.T, c *cells) {
	t.Helper()
	for _, p := range plansInUse() {
		c.add(t, "looks", p.both(), func(r *rand.Rand) []tally {
			f := newFastRule()
			var end, either, worse, saves, bad, good, stopped, missed, on, onHeld int
			shown := 0.0
			for range pairTrials {
				l, _ := record(r, f, p, 0.9, noLoss)
				first := mean(l[0].price)
				worse += b2i(l[0].worse || l[1].worse)
				saves += b2i(l[0].saves || l[1].saves)
				bad += b2i(l[0].saves || first <= 0 && l[1].saves)
				good += b2i(l[0].saves || first >= 0 && l[1].saves)
				if first > 0.05 {
					stopped++
					shown += first
					if low, high := aroundMean(l[0].price); low > 0 || high < 0 {
						missed++
					}
				}
				l, _ = record(r, f, p, 0.9, evenLoss)
				end += b2i(l[1].held)
				either += b2i(l[0].held || l[1].held)
				if l[0].losses <= l[0].wins {
					on++
					onHeld += b2i(l[1].held)
				}
			}
			return append(hits(pairTrials, end, either, worse, saves, bad, good), tally{shown, float64(stopped)}, tally{float64(missed), float64(stopped)}, tally{float64(onHeld), float64(on)})
		})
	}
}

const realRise = 0.15

func disagreeCell(p recordingPlan, w world, change float64) string {
	return fmt.Sprintf("%s, %s, %+.0f%%", p.both(), w.name, 100*change)
}

func provenEitherWay(values []float64) bool {
	opposite := make([]float64, len(values))
	for i, value := range values {
		opposite[i] = -value
	}
	_, down := fastSaving(values, EachLook)
	_, up := fastSaving(opposite, EachLook)
	return down || up
}

func disagreeCells(t *testing.T, c *cells) {
	t.Helper()
	for _, p := range plansInUse() {
		for _, w := range worlds()[:2] {
			for _, change := range []float64{0, realRise} {
				c.add(t, "disagree", disagreeCell(p, w, change), func(r *rand.Rand) []tally {
					var first, end, either, lost int
					for range pairTrials {
						looks := paidAtEachLook(r, p, change, w.between, w.within)
						early, late := provenEitherWay(looks[0]), provenEitherWay(looks[1])
						first, end = first+b2i(early), end+b2i(late)
						either, lost = either+b2i(early || late), lost+b2i(early && !late)
					}
					return hits(pairTrials, first, end, either, lost)
				})
			}
		}
	}
}

type disagreement struct {
	rows                              string
	falseGone, evenGone, unevenGone   float64
	end, either, more, unevenAtTheEnd float64
}

func disagreeRows(t *testing.T, c *cells) disagreement {
	t.Helper()
	var out disagreement
	proven, gone := [3]float64{}, [3]float64{}
	for i, p := range plansInUse() {
		for j, change := range []float64{0, realRise} {
			for k, w := range worlds()[:2] {
				at := func(n int) float64 { return c.at("disagree", disagreeCell(p, w, change), n) }
				if i == 3 {
					what := "nothing"
					if change > 0 {
						what = fmt.Sprintf("every job costs %.0f%% more", 100*change)
					}
					out.rows += fmt.Sprintf("| %s, %s | %.1f | %.1f | %.1f | %.1f |\n", what, w.name, at(0), at(1), at(2), at(3))
				}
				proven[j*(k+1)] += at(0)
				gone[j*(k+1)] += at(3)
				if change == 0 {
					out.end, out.either = max(out.end, at(1)), max(out.either, at(2))
					continue
				}
				out.more = max(out.more, at(2)-at(1))
				if k == 1 {
					out.unevenAtTheEnd = max(out.unevenAtTheEnd, at(1))
				}
			}
		}
	}
	out.falseGone, out.evenGone, out.unevenGone = 100*gone[0]/proven[0], 100*gone[1]/proven[1], 100*gone[2]/proven[2]
	if out.end > 2.5 || out.either > 5 {
		t.Errorf("a change that is not there is proven in %.1f%% at the end and in %.1f%% at either look", out.end, out.either)
	}
	return out
}

type stopping struct{ early, change, missed, heldOfAll, heldOfRest float64 }

func lookRows(t *testing.T, c *cells) (rows string, s stopping) {
	t.Helper()
	for i, p := range plansInUse() {
		at := func(k int) float64 { return c.at("looks", p.both(), k) }
		rows += "| " + p.both()
		for k := range 6 {
			rows += fmt.Sprintf(" | %.1f", at(k))
			if k > 1 && at(k) > 2.5 {
				t.Errorf("%s: number %d: something that is not there is found in %.1f%%", p.both(), k, at(k))
			}
		}
		rows += " |\n"
		s.early = max(s.early, at(1))
		if i == 0 {
			s = stopping{s.early, 100 * math.Expm1(at(6)/100), at(7), at(0), at(8)}
		}
	}
	return rows, s
}

func poisson(r *rand.Rand, mean float64) float64 {
	limit, p, n := math.Exp(-mean), 1.0, -1.0
	for p > limit {
		p *= r.Float64()
		n++
	}
	return n
}

type amountKind struct {
	name            string
	level, together float64
	smooth          bool
}

func kindsOfAmounts() []amountKind {
	return []amountKind{
		{"time or tokens, the same everywhere", 0, 0, true},
		{"time or tokens, another effect in each project", 0, 0.25, true},
		{"calls, many ties", 3, 0, false},
		{"calls, another effect in each project", 3, 0.4, false},
		{"reasoning calls, half are zero", 0.6, 0, false},
		{"reasoning calls, half are zero, another effect in each project", 0.6, 0.6, false},
		{"rare, nine of ten are zero", 0.1, 0, false},
	}
}

func amountCells(t *testing.T, c *cells) {
	t.Helper()
	for _, kind := range kindsOfAmounts() {
		c.add(t, "amounts", kind.name, func(r *rand.Rand) []tally {
			var found [7]int
			for range savingTrials {
				var runs []Used
				var diffs, before, after []float64
				var members []member
				for l, planned := range plansInUse()[0].last {
					effect, project := kind.together*r.NormFloat64(), fmt.Sprint(l)
					for k, count := range planned {
						size, sum, other := 0.5*r.NormFloat64(), 0.0, 0.0
						for range count {
							var a, b float64
							if kind.smooth {
								a, b = math.Exp(size+unsteady*r.NormFloat64()-effect/2), math.Exp(size+unsteady*r.NormFloat64()+effect/2)
							} else {
								a, b = poisson(r, kind.level*math.Exp(size-effect/2)), poisson(r, kind.level*math.Exp(size+effect/2))
							}
							runs = append(runs, Used{project + "/" + fmt.Sprint(k), project, &a, &b})
							diffs, before, after = append(diffs, b-a), append(before, a), append(after, b)
							sum, other = sum+a, other+b
						}
						members = append(members, member{project, balance(sum, other)})
					}
				}
				byJob, byProject := joined(members)
				doubled := doubledRanks(append(append([]float64{}, before...), after...))
				seen, n := 0, len(before)
				for _, rank := range doubled[n:] {
					seen += rank
				}
				up, down, _ := directions(byProject)
				flips, _ := flipTest(byProject)
				more, less, _ := directions(stillBalances(smallestInUse).votes(byProject))
				whole := notProven
				if below(SignTest(more, less), significant) {
					whole = CompareRuns(runs, "lower", smallestInUse, false).Verdict
				}
				for i, hit := range []bool{
					SignedRank(diffs) < significant, bellSplit(doubled, n, n, float64(seen-n*(n+1))/2) < significant,
					SignedRank(byJob) < significant, flips < significant, SignedRank(byProject) < significant,
					SignTest(up, down) < significant, whole == improves || whole == worsens,
				} {
					found[i] += b2i(hit)
				}
			}
			return hits(savingTrials, found[:]...)
		})
	}
}

func amountRows(t *testing.T, c *cells) (rows string) {
	t.Helper()
	for _, kind := range kindsOfAmounts() {
		rows += "| " + kind.name
		for i := range 7 {
			found := c.at("amounts", kind.name, i)
			rows += fmt.Sprintf(" | %.1f", found)
			if i > 4 && found > 5 {
				t.Errorf("%s: test %d finds a change in %.1f%%", kind.name, i, found)
			}
		}
		rows += " |\n"
	}
	return rows
}

type shapeRates struct{ coin, ranks, coinDearer, ranksDearer float64 }

func onTheScale(measured []shape) (out []source) {
	const draws = 400_000
	for _, s := range withoutAChange(measured) {
		r, center := rand.New(rand.NewPCG(9, 9)), 0.0
		for range draws {
			center += math.Tanh(s.draw(r)/2) / draws
		}
		out = append(out, source{s.name, func(r *rand.Rand) float64 { return math.Tanh(s.draw(r)/2) - center }})
	}
	return out
}

type shapeSize struct{ projects, jobs int }

func shapeSizes() []shapeSize { return []shapeSize{{13, 1}, {16, 3}} }

func (z shapeSize) of(s source) string {
	return fmt.Sprintf("%s, %d projects, %d jobs each", s.name, z.projects, z.jobs)
}

func measuredSources(t *testing.T) []source {
	t.Helper()
	var measured []shape
	readData(t, "shapes.json", &measured)
	return onTheScale(measured)
}

func shapeCells(t *testing.T, c *cells) {
	t.Helper()
	for _, s := range measuredSources(t) {
		for _, size := range shapeSizes() {
			c.add(t, "shapes", size.of(s), func(r *rand.Rand) []tally {
				found := [4]int{}
				for range shapeTrials {
					values := make([]float64, size.projects)
					for l := range values {
						for range size.jobs {
							values[l] += s.draw(r) / float64(size.jobs)
						}
					}
					votes := stillBalances(smallestInUse).votes(values)
					up, down, _ := directions(votes)
					coin, ranks := SignTest(down, up), SignedRank(votes)
					if !below(min(coin, ranks), EachLook) {
						continue
					}
					ends := fastEnds(values)
					whole := below(coin, EachLook) && below(ranks, significant)
					found[0] += b2i(whole && down > up && ends[1] < 0)
					found[1] += b2i(whole && up > down && ends[0] > 0)
					found[2] += b2i(ends[1] < 0 && below(ranks, EachLook))
					found[3] += b2i(ends[0] > 0 && below(ranks, EachLook))
				}
				return hits(shapeTrials, found[:]...)
			})
		}
	}
}

func shapeRows(t *testing.T, c *cells) (rows string, worst shapeRates) {
	t.Helper()
	for _, s := range measuredSources(t) {
		rows += "| " + s.name
		for _, size := range shapeSizes() {
			at := func(k int) float64 { return c.at("shapes", size.of(s), k) }
			rows += fmt.Sprintf(" | %.1f | %.1f", at(0), at(1))
			worst = shapeRates{max(worst.coin, at(0)), max(worst.ranks, at(2)), max(worst.coinDearer, at(1)), max(worst.ranksDearer, at(3))}
		}
		rows += " |\n"
	}
	return rows, worst
}

const pairsText = pairsStart + `
## Recordings in pairs: how often the rules are right

Every recording of this chapter is invented. So the truth is known, and every answer of the rules can be checked. The tables were computed on 2026-12-24, when the results of some recordings had been opened. They use none of them, and [the row of each rule](CHANGES.md) says what was known when we wrote it.

[This code](../internal/stats/pairs_simulation_test.go) writes the text and the tables, and it keeps [the count behind every number](../internal/stats/testdata/simulated.json). The check of this repository compares the page with these counts and simulates every tenth cell of each table again. Each of its numbers must come out the same to a tenth of a point. This command simulates all of them and writes the page. With ` + "`-resume`" + ` behind it, an interrupted run goes on:

` + "```sh\ngo test -tags simulation -run TestTheRulesForPairs -timeout 4h ./internal/stats -args -update # long: it simulates for hours and writes this page again\n```" + `

A pair is one run with the tool and one without it, for the same job in the same words. The first part is published while the recording goes on. The size at the end is fixed before the first run. These sizes are in use. The one with 11 projects is html-to-markdown, which was planned with 13 and lost two jobs:

| Projects | Jobs | Pairs in the first part | Pairs at the end |
|---|---|---|---|
%s
**What is assumed.** Every project has its own share of right answers, drawn around the common one, and every job its own around that of its project. Two runs in one project resemble each other by 0.15, and two runs of one job by a further 0.20 (0 is not at all, 1 is always the same answer). For the price there are two worlds:

- **Alike and steady.** The effect of the tool differs by 5%% from project to project, and again by 5%% from job to job. Two equal runs differ by 15%%.
- **Different and unsteady.** The same with 15%%, 15%% and 35%%.

We chose these strengths before any recording could show them. If the real ones are larger, every answer below is less certain than it says. So the page of each recording computes from its own spread the smallest change that it could have seen, and does not use these tables.

Each number about right answers comes from 10,000 invented recordings and is uncertain by at most 1.0 point, and by 0.3 points near 2. The tables of real savings use 4,000 recordings (at most 1.6 points), the one of amounts with zeros too (0.7 points near 5), and the one of the shapes 20,000 (0.2 points near 2).

### How many projects have to agree

The coin test counts projects and nothing else, so it has few steps. The table shows how many projects must have become cheaper. A project that changed by less than 1%% does not count. It is as if the recording had one project less.

| Projects | One main question | Each of two | Each of three | Each of nine other questions |
|---|---|---|---|---|
%s
The first part and the end use the same limits for the main questions, 2.5%% each. A case asks [ten questions at most](STATISTICS.md#several-questions-the-correction-of-holm). The other nine wait for the end and share 5%%. With several questions the table shows the hardest step of [the correction](EXACT-RULES.md#which-questions-holm-corrects-together): the later steps need fewer projects.

### How often a real saving is proven

In these recordings the tool really makes every job cheaper, on average by the share above the column. The numbers say in how many of 100 recordings the whole rule proves it.

One main question:

| Recording | Alike and steady: 10%% | 20%% | 30%% | Different and unsteady: 10%% | 20%% | 30%% |
|---|---|---|---|---|---|---|
%s
Three main questions, the hardest step of the correction:

| Recording | Alike and steady: 10%% | 20%% | 30%% | Different and unsteady: 10%% | 20%% | 30%% |
|---|---|---|---|---|---|---|
%s
**A saving of 10%% stays mostly unproven** unless projects are alike and runs are steady. "Not proven" then says nothing about it. The two worlds are the ends. In between, the first recording of the table proves a saving of 20%% in %.0f of 100 when only the runs are unsteady, and in %.0f when only the projects are different.

### How often "quality held" is said

"Held" means that a loss of 10 points or more is excluded. Here nothing is lost, so "held" is right and should be frequent:

| Recording | 95%% right | 90%% right | 80%% right |
|---|---|---|---|
%s
**50 pairs are not enough.** With 90%% right answers they say "held" in at most %.0f of 100 recordings. The sizes in use say it in %.0f to %.0f. When only 80%% of the answers are right, even they say it in only %.0f to %.0f.

Here something is lost. Each cell is the highest of the three shares of right answers:

| Recording | Every job loses 5 points | Every job loses 10 points | One kind of job in ten always fails | One kind of project in ten always fails |
|---|---|---|---|---|
%s
In the first column "held" is no error, because it does not say "no loss". A reader must not take it for that: the sizes in use say it there in up to %.1f of 100 recordings. In the other columns 10 points are lost on average, so "held" is wrong for jobs in general, and 2.5 of 100 is the most that we allow. When every job loses the same, the rule keeps that. When the loss sits in one kind of job or project, it does not: "held" is then said in up to %.1f of 100 recordings.

**No test sees what is not there.** When a tool fails in one kind of project out of ten, many recordings hold no project of that kind. So a page says "held on these jobs" and names their number. It says "held" without these words only from %d separate projects on, where %.1f%% of recordings hold none of the kind. For its own jobs the answer is right: in at most %.1f of 100 recordings of the sizes in use, "held" was said although these same jobs had really lost 10 points or more.

### The first part, and stopping early

All numbers are errors in 100 recordings, with 90%% right answers. In the first two columns every job loses 10 points. In the others nothing is lost, and the price is the same on average. A saving is counted here with the coin test alone, as the only main question. That is the least strict case.

| Recording | "Held", said only at the end (in use) | "Held", if the first part could say it too | "Worse" at either look (in use) | "Saves" at either look (in use) | "Saves", when a bad first part ends the recording | "Saves", when a good one ends it |
|---|---|---|---|---|---|---|
%s
**"Held" waits for the end, and "worse" does not.** If both looks could say "held", it would be wrong in up to %.1f of 100 recordings, which is more than the 2.5 that we allow. A loss may be named after the first part, with a limit of 2.5%% at each look.

**Stopping early makes no false claim, but it bends what is shown.** Suppose that a tool without any effect on the price is stopped because its first part looked more than 5%% dearer. In the first recording of the table, the change that stays on the page is then %+.1f%% on average, and its range misses the truth in %.0f of 100 cases instead of about 5. Quality bends too. When every job loses 10 points, "held" is said for %.1f of 100 tools that started, and for %.1f of 100 that went on because their first part showed no loss. So a stopped tool stays on the page as a first part.

### When the first part and the end disagree

[The last look decides](EXACT-RULES.md#when-the-two-looks-disagree). This table counts what that does. Each recording has 13 projects with one job each, 52 pairs in the first part and 130 at the end. The price is its only main question, and the whole rule judges it, in both directions. The numbers say how many of 100 recordings prove a change. We made this table on 2026-12-24, after the two looks at ` + "`comby`" + ` had disagreed, and 15%% is close to the change that we had seen there.

| What really changes | Proven by the first part | Proven at the end | Proven by one of the two or by both | Proven by the first part and not at the end |
|---|---|---|---|---|
%s
**A proof that goes away says neither yes nor no.** Over all sizes in use, the end takes back %.0f of 100 false proofs of a first part. It takes back real ones too: %.0f of 100 when projects are alike and runs are steady, and %.0f of 100 when they are not. In that second world even the end proves a rise of 15%% in at most %.0f of 100 recordings.

**A proof of either look could stand as well.** Such a rule would keep the promise of 5 in 100: over all sizes it proves a change that is not there in up to %.1f of 100 recordings, and the end alone does so in up to %.1f. It would also find up to %.1f more real rises of 15%% in 100 recordings. We chose the end alone, and [the rule](EXACT-RULES.md#when-the-two-looks-disagree) says why.

### Which test holds for amounts with many zeros and ties

Here nothing changes on average. Each cell says in how many of 100 recordings a test still finds a change, in either direction, at a limit of 5%%. A test that holds stays at or below 5. All recordings have the first size of the table above.

| Amount | Signed ranks over all pairs | Mann-Whitney over all runs | Signed ranks over jobs | Random signs over projects | Signed ranks over projects | **Coin test over projects** | **The whole rule** |
|---|---|---|---|---|---|---|---|
%s
**Every test that counts runs or jobs as separate proof fails as soon as the tool acts differently in each project.** The tests over projects hold within the error of this table, with zeros and ties too. They count every way in which the sides could have been exchanged, so equal values and zeros are part of the count and not an exception to it. The coin test decides. The interval and the signed ranks can only take a proof away. When more than half of the jobs have zero on both sides, [the whole rule gives no verdict at all](EXACT-RULES.md#when-most-jobs-have-none).

**Mann-Whitney errs in both directions here,** because it forgets which runs belong together. In the first row it finds %.1f where luck alone should give 5, so it is nearly blind for real changes as well. When the calls change differently in each project, it finds %.1f. So [this program refuses it for runs in pairs](STATISTICS.md#why-we-do-not-use-mann-whitney-for-pairs).

### What the coin test does not say

The coin test answers "do most projects get cheaper?". That is not the same as "does the price fall on average?". Here the average does not change at all. But the changes have the shapes that we once measured in texts, and some of them are lopsided: many small changes on one side and a few large ones on the other. The numbers say in how many of 100 recordings the whole rule still says "cheaper" or "dearer", as the only main question.

| Shape of the changes | 13 projects, one job each: cheaper | dearer | 16 projects, three jobs each: cheaper | dearer |
|---|---|---|---|---|
%s
With a limit of 2.5%% for both directions, 1.25 would be the most for each if every shape were even. "Cheaper" comes up to %.1f times and "dearer" up to %.1f times. In those recordings most projects really did become cheaper or dearer. So the page says "in most of the examples that changed", never "on average", and puts the average and its range beside it. If the signed ranks decided in place of the coin test, the highest numbers would be %.1f and %.1f. Where these errors are frequent, several jobs in each project make them rarer, because the average of several changes is more even than one change.
`

func TestTheRulesForPairsAreUpToDate(t *testing.T) {
	c := openCells(t)
	t.Run("cells", func(t *testing.T) {
		savingCells(t, c)
		heldCells(t, c)
		lookCells(t, c)
		disagreeCells(t, c)
		amountCells(t, c)
		shapeCells(t, c)
	})
	sizes, steps := sizeRows()
	one, three, middle := savingRows(c)
	held := heldRows(t, c)
	looks, s := lookRows(t, c)
	two := disagreeRows(t, c)
	shapes, worst := shapeRows(t, c)
	got := fmt.Sprintf(pairsText, sizes, steps, one, three, middle[0], middle[1], held.right, held.fifty,
		held.usual[0], held.usual[1], held.hard[0], held.hard[1], held.wrong, held.halfLost, held.away,
		JobsForAll, 100*math.Pow(0.9, JobsForAll), held.same, looks, s.early, s.change, s.missed, s.heldOfAll, s.heldOfRest,
		two.rows, two.falseGone, two.evenGone, two.unevenGone, two.unevenAtTheEnd, two.either, two.end, two.more, amountRows(t, c),
		c.at("amounts", kindsOfAmounts()[0].name, 1), c.at("amounts", kindsOfAmounts()[3].name, 1),
		shapes, worst.coin, worst.coinDearer, worst.ranks, worst.ranksDearer)
	if len(c.missing) > 0 {
		t.Fatalf("%d numbers were never simulated, such as %s", len(c.missing), c.missing[0])
	}
	raw, err := os.ReadFile(intervals)
	if err != nil {
		t.Fatal(err)
	}
	before, now, _ := strings.Cut(string(raw), pairsStart)
	if *update {
		if err := os.WriteFile(intervals, []byte(strings.TrimRight(before, "\n")+"\n\n"+got), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	if pairsStart+now != got {
		t.Errorf("docs/INTERVALS.md is not what this code gives:\n%s", got)
	}
}
