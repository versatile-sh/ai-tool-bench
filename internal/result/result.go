// Package result is the exact shape of the published files results/<case>.json and results/index.json.
package result

// Result is everything known about one case.
type Result struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Question string `json:"question"`
	Limits   string `json:"limits"`
	// NoSaving says why the change of a case is no saving; such a case is left out of every sum over the benchmark.
	NoSaving string  `json:"no_saving,omitempty"`
	Order    int     `json:"order"`
	Evidence string  `json:"evidence"`
	Harness  Harness `json:"harness"`
	// IndependentItems says why each item is its own evidence, in a case whose items have no family.
	IndependentItems string         `json:"independent_items,omitempty"`
	Warnings         []string       `json:"warnings,omitempty"`
	Exhibits         []Exhibit      `json:"exhibits"`
	Arms             []Arm          `json:"arms"`
	MetricSpecs      []Metric       `json:"metric_specs"`
	Inputs           Ordered[Input] `json:"inputs"`
	Standings        []Standing     `json:"standings"`
	Comparisons      []Comparison   `json:"comparisons"`
	Overhead         []Overhead     `json:"overhead"`
	Claims           []Claim        `json:"claims"`
	Promises         []Promised     `json:"promises,omitempty"`
	Items            []Item         `json:"items"`
}

// Harness says how the test is built, so that a reader can judge the test before reading a number.
type Harness struct {
	Board          string `json:"board"`
	Concept        string `json:"concept"`
	Agent          string `json:"agent"`
	Model          string `json:"model"`
	Tasks          string `json:"tasks"`
	Runs           string `json:"runs"`
	Isolation      string `json:"isolation"`
	Judge          string `json:"judge"`
	Quality        string `json:"quality"`
	MeasuredBy     string `json:"measured_by"`
	MeasuredByKind string `json:"measured_by_kind"`
	Independent    bool   `json:"independent"`
	Date           string `json:"date,omitempty"`
	Example        string `json:"example"`
	// Sessions is how many public agent sessions the choice of the items rests on; they are at SessionsURL.
	Sessions    int    `json:"sessions,omitempty"`
	SessionsURL string `json:"sessions_url,omitempty"`
	// Provisional says why the result may still change; empty means that it is final.
	Provisional string `json:"provisional,omitempty"`
}

// Selftest is results/selftest.json: how many deliberate mistakes the tests were given and how many they noticed.
type Selftest struct {
	Command   string `json:"command"`
	Date      string `json:"date"`
	Attempted int    `json:"attempted"`
	Caught    int    `json:"caught"`
}

// Exhibit is a piece of a pinned source shown exactly as it is, such as a task or its hidden check.
type Exhibit struct {
	Title  string `json:"title"`
	Item   string `json:"item,omitempty"`
	Source string `json:"source"`
	Run    string `json:"run"`
	Text   Text   `json:"text"`
}

// Arm is one side of the experiment: the original, a cheap control or the tool.
// Hook is the tool's own command that is given Run and decides what an agent would run instead.
type Arm struct {
	Name string `json:"name"`
	Role string `json:"role"`
	Key  string `json:"key,omitempty"`
	Run  string `json:"run,omitempty"`
	Hook string `json:"hook,omitempty"`
	// Why says why this side is the reference of the case.
	Why string `json:"why,omitempty"`
	// ToolRuns says in how many runs the tool was used at all, when somebody counted it.
	ToolRuns *ToolRuns `json:"tool_runs,omitempty"`
}

// ToolRuns is a count of the runs that used a tool, and where that count was published.
type ToolRuns struct {
	Used  int    `json:"used"`
	Of    int    `json:"of"`
	Where string `json:"where"`
}

// Metric says what is measured and which direction is good; the empty direction means lower.
type Metric struct {
	Name   string `json:"name"`
	Better string `json:"better,omitempty"`
	Field  string `json:"field,omitempty"`
	YesNo  bool   `json:"yes_no,omitempty"`
}

// Input is one pinned download.
type Input struct {
	Kind   string `json:"kind"`
	URL    string `json:"url"`
	Commit string `json:"commit,omitempty"`
	SHA256 string `json:"sha256,omitempty"`
	Depth  int    `json:"depth,omitempty"`
}

// Comparison is one thesis with every number that supports or weakens it; the first metric decides.
type Comparison struct {
	Arm      string           `json:"arm"`
	Against  string           `json:"against"`
	Thesis   string           `json:"thesis"`
	Main     bool             `json:"main,omitempty"`
	Metrics  Ordered[Paired]  `json:"metrics"`
	Outcomes Ordered[Quality] `json:"outcomes,omitempty"`
	State    string           `json:"state"`
	*Facts
	FactsByKind        Ordered[Facts] `json:"facts_by_kind,omitempty"`
	ExitCodesPreserved *int           `json:"exit_codes_preserved,omitempty"`
	Groups             Ordered[Group] `json:"groups,omitempty"`
	// PerRightResult has tokens, cost and time of whole jobs with a check.
	PerRightResult Ordered[PerRight] `json:"per_right_result,omitempty"`
	// Weighted belongs to whole jobs, for a tool against the agent alone.
	Weighted *Weighted `json:"weighted,omitempty"`
}

// Weighted joins quality, price and time to one change; below zero is good, and Withheld says why there is no number.
type Weighted struct {
	Withheld    string      `json:"withheld,omitempty"`
	Independent int         `json:"independent"`
	AttemptsPct *float64    `json:"attempts_pct,omitempty"`
	PricePct    *float64    `json:"price_pct,omitempty"`
	TimePct     *float64    `json:"time_pct,omitempty"`
	ChangePct   *float64    `json:"change_pct,omitempty"`
	CI95Pct     *[2]float64 `json:"ci95_pct,omitempty"`
}

// The reasons why quality, price and time are not joined.
const (
	LosesQuality = "loses quality"
	PartMissing  = "a part is missing: "
)

// PerRight is what one right result takes on both sides: everything that all runs used, divided by the right ones.
// A side without a right result has no number, and too few items or one lucky item leave no range.
type PerRight struct {
	N           int         `json:"n"`
	Dropped     int         `json:"dropped"`
	Independent int         `json:"independent"`
	Reference   *float64    `json:"reference"`
	Candidate   *float64    `json:"candidate"`
	ChangePct   *float64    `json:"change_pct,omitempty"`
	CI95Pct     *[2]float64 `json:"ci95_pct,omitempty"`
	Verdict     string      `json:"verdict"`
}

// Facts counts the pieces of information of the original that are still visible.
type Facts struct {
	Kept   int `json:"facts_kept"`
	Wanted int `json:"facts_wanted"`
}

// Count gives the same numbers as passed of total.
func (f Facts) Count() Count { return Count{Passed: f.Kept, Total: f.Wanted} }

// Paired summarises one metric over pairs of the same item; Effect is nil when no pair is usable.
// Independent counts the families of similar items and the items without a family; every test is made over them.
type Paired struct {
	N           int `json:"n"`
	Dropped     int `json:"dropped"`
	Independent int `json:"independent"`
	// Says names what a proven verdict means for this metric, such as a shorter output.
	Says string `json:"says,omitempty"`
	*Effect
	// VisiblePct is the smallest real improvement that a test like this one proves in 80 of 100 repeats.
	VisiblePct *float64 `json:"visible_pct,omitempty"`
	Verdict    string   `json:"verdict"`
	Settled    *Settled `json:"settled,omitempty"`
	Stress     *Stress  `json:"stress,omitempty"`
}

// Settled says what a deciding verdict had to survive inside its case; Alone is the verdict before that.
// Questions are those of its own family; Second is true for the others of a case that names its main questions.
type Settled struct {
	Alone        string  `json:"alone"`
	OtherCounter string  `json:"other_counter,omitempty"`
	Questions    int     `json:"questions"`
	Second       bool    `json:"second,omitempty"`
	CorrectedP   float64 `json:"corrected_p"`
	LostTo       string  `json:"lost_to,omitempty"`
}

// The reasons why a verdict that looked proven alone is not proven.
const (
	LostToCounter   = "the other token counter"
	LostToQuestions = "the number of questions"
)

// Effect is the size of a change and how sure it is; below 6 independent values there is no interval.
type Effect struct {
	ReferenceTotal   float64     `json:"reference_total"`
	CandidateTotal   float64     `json:"candidate_total"`
	TotalChangePct   float64     `json:"total_change_pct"`
	MedianChangePct  float64     `json:"median_change_pct"`
	GeomeanChangePct float64     `json:"geomean_change_pct"`
	CI95Pct          *[2]float64 `json:"ci95_pct,omitempty"`
	Better           int         `json:"better"`
	Worse            int         `json:"worse"`
	Equal            int         `json:"equal"`
	SignTestP        float64     `json:"sign_test_p"`
}

// Stress records the attempts to overturn a verdict.
type Stress struct {
	SameWithoutOneItem int     `json:"same_without_one_item"`
	Items              int     `json:"items"`
	SameWithOtherSeeds int     `json:"same_with_other_seeds"`
	Seeds              int     `json:"seeds"`
	FlipTestP          float64 `json:"flip_test_p"`
	FlipTestExact      bool    `json:"flip_test_exact"`
	FlipTestAgrees     bool    `json:"flip_test_agrees"`
	Robust             bool    `json:"robust"`
}

// Standing is one row of the scoreboard: one side of the experiment with its own scores.
type Standing struct {
	Arm     string         `json:"arm"`
	Role    string         `json:"role"`
	Quality Ordered[Pass]  `json:"quality,omitempty"`
	Scores  Ordered[Score] `json:"scores"`
}

// Score is one metric of one side, over the items that every side has; the change is against the baseline.
type Score struct {
	N         int         `json:"n"`
	Total     float64     `json:"total"`
	Mean      float64     `json:"mean"`
	Min       float64     `json:"min"`
	P25       float64     `json:"p25"`
	Median    float64     `json:"median"`
	P75       float64     `json:"p75"`
	P90       float64     `json:"p90"`
	Max       float64     `json:"max"`
	ChangePct *float64    `json:"change_pct,omitempty"`
	CI95Pct   *[2]float64 `json:"ci95_pct,omitempty"`
}

// Count is how often something was done right.
type Count struct {
	Passed int `json:"passed"`
	Total  int `json:"total"`
}

// Pass is a Count as a percentage; the 95% Wilson interval is absent when everything was counted and nothing sampled.
// Promise marks the commands that kept a promise of the project, out of those it is about.
type Pass struct {
	Count
	Promise bool        `json:"promise,omitempty"`
	Pct     float64     `json:"pct"`
	CI95Pct *[2]float64 `json:"ci95_pct,omitempty"`
}

// Quality compares how often the job was still done; it is held when a loss of MarginPoints is excluded.
type Quality struct {
	Reference        Pass        `json:"reference"`
	Candidate        Pass        `json:"candidate"`
	DifferencePoints float64     `json:"difference_points"`
	CI95Points       *[2]float64 `json:"ci95_points,omitempty"`
	MarginPoints     float64     `json:"margin_points"`
	Better           int         `json:"better"`
	Worse            int         `json:"worse"`
	Equal            int         `json:"equal"`
	SignTestP        *float64    `json:"sign_test_p,omitempty"`
	Verdict          string      `json:"verdict"`
}

// The verdicts of a Quality.
const (
	QualityHeld      = "held"
	QualityBetter    = "better"
	QualityWorse     = "worse"
	QualityNotProven = "not proven"
)

// The states of a Comparison: the saving of the deciding metric read together with the first outcome.
const (
	SavesQualityHeld        = "saves-quality-held"
	SavesQualityLost        = "saves-quality-lost"
	SavesQualityNotProven   = "saves-quality-not-proven"
	SavesQualityNotMeasured = "saves-quality-not-measured"
	SavingNotProven         = "saving-not-proven"
	NoChange                = "no-change"
	CostsMore               = "costs-more"
	TooFew                  = "too-few-to-tell"
	NoSavingClaimed         = "no-saving-claimed"
	NoData                  = "no-data"
)

// Overhead is the text a tool adds by itself.
type Overhead struct {
	Name   string `json:"name"`
	Per    string `json:"per"`
	Tokens int    `json:"tokens"`
}

// Claim is a number the tool's own project published, next to the same number recomputed.
type Claim struct {
	Arm        string  `json:"arm"`
	Against    string  `json:"against"`
	Metric     string  `json:"metric"`
	Stat       string  `json:"stat"`
	Published  float64 `json:"published"`
	Tolerance  float64 `json:"tolerance"`
	Where      string  `json:"where"`
	Recomputed float64 `json:"recomputed"`
	Matches    bool    `json:"matches"`
}

// Item is one test item with every measurement; Facts starts with the key "wanted", then one key per arm.
// FactsAfterCut repeats it per metric with a host cut; an empty hook answer leaves the command as it was.
type Item struct {
	ID          string                     `json:"id"`
	Group       string                     `json:"group,omitempty"`
	Family      string                     `json:"family,omitempty"`
	Title       string                     `json:"title,omitempty"`
	ExitCodes   Ordered[int]               `json:"exit_codes,omitempty"`
	Commands    Ordered[string]            `json:"commands,omitempty"`
	HookAnswers Ordered[string]            `json:"hook_answers,omitempty"`
	Metrics     Ordered[Ordered[*float64]] `json:"metrics"`
	// Means has the mean of the runs of an item, for a source that publishes them one by one; Metrics has their median.
	Means         Ordered[Ordered[*float64]] `json:"means,omitempty"`
	Outcomes      Ordered[Ordered[*Count]]   `json:"outcomes,omitempty"`
	Facts         Ordered[int]               `json:"facts,omitempty"`
	FactsByKind   Ordered[Ordered[int]]      `json:"facts_by_kind,omitempty"`
	FactsAfterCut Ordered[Ordered[int]]      `json:"facts_after_cut,omitempty"`
	// FactsShared counts, per view ("all" or a metric with a host cut) and per comparison ("a vs b"), what both sides show.
	FactsShared Ordered[Ordered[int]] `json:"facts_shared,omitempty"`
	Texts       Ordered[[]Text]       `json:"texts,omitempty"`
	// Promises tells per promise whether the item kept it; Returned is what the command named by a cut output printed.
	Promises Ordered[bool] `json:"promises,omitempty"`
	Returned Ordered[Text] `json:"returned,omitempty"`
}

// Text points at the published copy of one measured text; without a File it is only described.
type Text struct {
	File       string `json:"file,omitempty"`
	Characters int    `json:"characters"`
	SHA256     string `json:"sha256"`
	// Withheld says what the text holds that must not be published.
	Withheld string `json:"withheld,omitempty"`
}

// NamesPerson is the reason why a text is withheld.
const NamesPerson = "holds the e-mail address of a person"

// Index lists every case and verdict, with a check over the whole benchmark that never changes a verdict.
type Index struct {
	Verdicts int         `json:"verdicts"`
	Luck     Luck        `json:"luck"`
	Cases    []IndexCase `json:"cases"`
}

// Luck is how many "improves" the benchmark publishes, how many survive Holm over every verdict,
// and how many are expected to be false (Benjamini and Hochberg).
type Luck struct {
	Improves      int     `json:"improves"`
	Survive       int     `json:"survive"`
	ExpectedFalse float64 `json:"expected_false"`
}

// IndexCase is the short form of one case.
type IndexCase struct {
	ID        string         `json:"id"`
	Title     string         `json:"title"`
	Question  string         `json:"question"`
	NoSaving  string         `json:"no_saving,omitempty"`
	Evidence  string         `json:"evidence"`
	Order     int            `json:"order"`
	Items     int            `json:"items"`
	Harness   Harness        `json:"harness"`
	Standings []Standing     `json:"standings"`
	Verdicts  []IndexVerdict `json:"verdicts"`
}

// IndexVerdict is the deciding metric of one comparison; Label is the wording shown to a reader.
// Checked and Unchecked split it into the items with and without a quality check, when there are both.
type IndexVerdict struct {
	Arm     string `json:"arm"`
	Against string `json:"against"`
	Thesis  string `json:"thesis"`
	Metric  string `json:"metric"`
	Paired
	Checked              *Paired  `json:"checked,omitempty"`
	Unchecked            *Paired  `json:"unchecked,omitempty"`
	State                string   `json:"state"`
	Quality              *Quality `json:"quality,omitempty"`
	Label                string   `json:"label"`
	Strength             string   `json:"strength"`
	CorrectedP           float64  `json:"corrected_p"`
	HoldsAfterCorrection bool     `json:"holds_after_correction"`
	*Facts
}
