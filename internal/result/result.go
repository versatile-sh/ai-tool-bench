// Package result is the exact shape of the published files results/<case>.json and results/index.json.
package result

import "strings"

// Result is everything known about one case.
type Result struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Short names the jobs of the case in a few words, for a table or a chart that names the tool beside it.
	Short string `json:"short,omitempty"`
	// Note stands beside the number of the case on the front page: whom the number does not hold for, in a few words.
	Note     string `json:"note,omitempty"`
	Question string `json:"question"`
	Limits   string `json:"limits"`
	// NoSaving says why the change of a case is no saving; such a case is left out of every sum over the benchmark.
	NoSaving string `json:"no_saving,omitempty"`
	// Apart says why a case counts nowhere, for example because another case has the same sessions. No index, chart or sum has it.
	Apart string `json:"apart,omitempty"`
	// Function is the one thing that all items of the case ask for; only such a case can say whether to call a tool for it.
	Function string `json:"function,omitempty"`
	Order    int    `json:"order"`
	Evidence string `json:"evidence"`
	// FirstPart is true while a recording has not reached the size that was fixed before it; quality is then never held.
	FirstPart bool `json:"first_part,omitempty"`
	// Pages says that every page of a case is of one kind; its losses then count only for that kind.
	Pages string `json:"pages,omitempty"`
	// PublicWith names the release that will make the tested program public. Until then no page may say that one can get it.
	PublicWith string `json:"public_with,omitempty"`
	// SmallestChange is the share of the value without the tool by which an example must move, up or down, to count as
	// changed. It is 0 in the cases that were published before this rule.
	SmallestChange float64 `json:"smallest_change,omitempty"`
	Harness        Harness `json:"harness"`
	// IndependentItems says why each item is its own evidence, in a case whose items have no family.
	IndependentItems string         `json:"independent_items,omitempty"`
	Warnings         []string       `json:"warnings,omitempty"`
	Exhibits         []Exhibit      `json:"exhibits"`
	Arms             []Arm          `json:"arms"`
	MetricSpecs      []Metric       `json:"metric_specs"`
	AnswerChecks     []AnswerCheck  `json:"answer_checks,omitempty"`
	Inputs           Ordered[Input] `json:"inputs"`
	Made             Ordered[Made]  `json:"made,omitempty"`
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
	// Tool names what this side runs, so that results of the same version can be found in other cases.
	Tool *Tool `json:"tool,omitempty"`
	// Plain names a way without a tool, such as "git status -sb"; the same words name the same way in every test.
	Plain string `json:"plain,omitempty"`
	// Sentence is what this side adds to the personal instructions, word for word; it has no tool.
	Sentence string `json:"sentence,omitempty"`
	// Asks says in plain words what an add-on asks the agent to do, when it changes the whole job and no single command.
	Asks string `json:"asks,omitempty"`
	// Pasted stands on a way to shorten a text that a person hands over. It names the test and the side that
	// measured the same way on single texts, as test/side, because only that test knows what the way leaves out.
	Pasted string `json:"pasted,omitempty"`
	// Ours marks a way that the people behind this benchmark made; the rule for a call is stricter with it.
	Ours bool `json:"ours,omitempty"`
	// Pages is the one kind of page that this side is asked about: WithFields or WithoutFields. Empty is every page.
	Pages string `json:"pages,omitempty"`
	// Waits names what has to come before a way of ours is switched on, whatever its numbers are: ForARecording or ForAPerson.
	Waits string `json:"waits,omitempty"`
	// ToolRuns says in how many runs the tool was used at all, when somebody counted it.
	ToolRuns *ToolRuns `json:"tool_runs,omitempty"`
}

// Tool is a tool under test; Input is the pinned download that holds it, and a recording has none.
type Tool struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Input   string `json:"input,omitempty"`
	// SHA256 names the download of a tool in a recording, which has no input here.
	SHA256 string `json:"sha256,omitempty"`
	// NotCounted is what the tool costs and what the numbers of this test leave out, such as the time to build an index.
	NotCounted string `json:"not_counted,omitempty" toml:"not_counted"`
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
	// Question is false for a number that is only shown: it gets no verdict and makes no other question harder.
	Question *bool `json:"question,omitempty"`
	// AskedLate is a yes or no that became a question after the recording: it makes the others harder and gets no verdict.
	AskedLate bool `json:"asked_late,omitempty"`
}

// Asked says whether the metric is one of the questions of its case.
func (m Metric) Asked() bool { return m.Question == nil || *m.Question }

const (
	// NotAsked stands in the place of a verdict for a metric that is only shown.
	NotAsked = "not asked"
	// NoVerdict stands there when only the totals say something.
	NoVerdict = "no verdict"
	// MostlyNone is the reason that a page gives for NoVerdict.
	MostlyNone = "in most jobs both sides have none, so only the totals say something"
)

// AnswerCheck recognises a right answer that was known before the test; one matching pattern is enough.
// The {marks} of a pattern are filled with the parts of the answer, and a check skips an answer without one of its marks.
type AnswerCheck struct {
	Name     string   `json:"name"`
	Patterns []string `json:"patterns"`
	// Named finds everything of this kind that a text names, with one named group per part; Wrong is the plural word for what is no right answer.
	Named []string `json:"named,omitempty"`
	Wrong string   `json:"wrong,omitempty"`
}

// Answer holds the parts of one right answer, such as a file and its line; a part can have several right values.
type Answer = Ordered[[]string]

// Input is one pinned download, or a folder that the command Run makes from the inputs named in From.
type Input struct {
	Kind   string   `json:"kind"`
	URL    string   `json:"url,omitempty"`
	Commit string   `json:"commit,omitempty"`
	SHA256 string   `json:"sha256,omitempty"`
	Depth  int      `json:"depth,omitempty"`
	From   []string `json:"from,omitempty"`
	Run    string   `json:"run,omitempty"`
}

// Unreleased says whether an input has its address in the release that will make the program of the case public.
func (r Result) Unreleased(in Input) bool {
	return r.PublicWith != "" && strings.Contains(in.URL, "/releases/download/v"+r.PublicWith+"/")
}

// Made is the size of an input after its command made it.
type Made struct {
	Files int   `json:"files"`
	Bytes int64 `json:"bytes"`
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

// Visible names the check that counts Facts.
const Visible = "information still visible"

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
	*Totals
	*Effect
	// OnlyTotals says why there is nothing beside the totals: no typical change, no interval and no verdict.
	OnlyTotals string `json:"only_totals,omitempty"`
	// JobsWithAny counts the jobs where at least one side used any, and stands only beside OnlyTotals.
	JobsWithAny *int `json:"jobs_with_any,omitempty"`
	// VisiblePct is the smallest real improvement that a test like this one proves in 80 of 100 repeats.
	VisiblePct *float64 `json:"visible_pct,omitempty"`
	Verdict    string   `json:"verdict"`
	// MostOnly is true when most of the examples that changed moved one way, which is no accident, although the average
	// may not have moved at all: its range touches zero. Such a change is not proven, and a page has to say both things.
	MostOnly bool     `json:"most_only,omitempty"`
	Settled  *Settled `json:"settled,omitempty"`
	Stress   *Stress  `json:"stress,omitempty"`
	// Checks is there when every run of one side has a partner on the other side.
	Checks *RunChecks `json:"checks,omitempty"`
}

// RunChecks counts the pairs of runs behind a Paired; the signed ranks can take a proof away and never give one.
type RunChecks struct {
	Pairs        int      `json:"pairs"`
	DroppedPairs int      `json:"dropped_pairs"`
	SignedRankP  *float64 `json:"signed_rank_p,omitempty"`
	TookAway     string   `json:"took_away,omitempty"`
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
	LostToLook      = "the limit for each look"
	LostToQuestions = "the number of questions"
	LostToRanks     = "the signed ranks"
	LostToFirstPart = "the first part of a recording"
)

// The two kinds of page that a case or a side can be about, told apart by whether a page has form fields.
const (
	WithFields    = "with form fields"
	WithoutFields = "without form fields"
)

// Totals adds up all values that have a partner on the other side.
type Totals struct {
	ReferenceTotal float64 `json:"reference_total"`
	CandidateTotal float64 `json:"candidate_total"`
}

// Effect is the size of a change and how sure it is; below 6 independent values there is no interval.
type Effect struct {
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
	Named   Ordered[Named] `json:"named,omitempty"`
	Scores  Ordered[Score] `json:"scores"`
}

// Named is how many different things one side names in the texts of a check, how many of them are wrong, and the wrong ones of the middle item.
type Named struct {
	Named       int     `json:"named"`
	Wrong       int     `json:"wrong"`
	MedianWrong float64 `json:"median_wrong"`
}

// Wrong compares how many wrong things two sides name; Fewer, More and Equal count families.
type Wrong struct {
	Reference int     `json:"reference"`
	Candidate int     `json:"candidate"`
	Fewer     int     `json:"fewer"`
	More      int     `json:"more"`
	Equal     int     `json:"equal"`
	SignTestP float64 `json:"sign_test_p"`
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
	// OnlyTotals says why there is no typical change beside the total.
	OnlyTotals string `json:"only_totals,omitempty"`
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
	// Pairs is there when every run of one side has a partner on the other side.
	Pairs   *QualityPairs `json:"pairs,omitempty"`
	Verdict string        `json:"verdict"`
	Wrong   *Wrong        `json:"wrong,omitempty"`
}

// QualityPairs says how sure a Quality is that was made of pairs of runs, and what its verdict had to survive.
// The interval of the Quality holds the three below; General is true with enough separate groups of jobs.
type QualityPairs struct {
	Pairs         int         `json:"pairs"`
	Dropped       int         `json:"dropped"`
	Jobs          int         `json:"jobs"`
	Independent   int         `json:"independent"`
	OnlyReference int         `json:"only_reference_right"`
	OnlyCandidate int         `json:"only_candidate_right"`
	McNemarP      float64     `json:"mcnemar_p"`
	OverPairs     [2]float64  `json:"ci95_over_pairs"`
	OverJobs      *[2]float64 `json:"ci95_over_jobs,omitempty"`
	OverFamilies  *[2]float64 `json:"ci95_over_families,omitempty"`
	General       bool        `json:"general"`
	LargestLoss   *GroupLoss  `json:"largest_loss,omitempty"`
	Alone         string      `json:"alone"`
	Questions     int         `json:"questions"`
	CorrectedP    float64     `json:"corrected_p"`
	LostTo        string      `json:"lost_to,omitempty"`
	AskedLate     bool        `json:"asked_late,omitempty"`
}

// GroupLoss names the group of jobs that lost the largest share of its right answers. Quality can be held although
// one group lost many, so a page names it. It is absent when no group lost any.
type GroupLoss struct {
	Name      string `json:"name"`
	Reference Count  `json:"reference"`
	Candidate Count  `json:"candidate"`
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

// Runs has the values of an item by metric and side; the value at a place belongs to the run with the label at that place.
// A yes is 1, a no is 0, and nil is a missing measurement.
type Runs struct {
	Labels []string                     `json:"labels"`
	Values Ordered[Ordered[[]*float64]] `json:"values"`
}

// Item is one test item with every measurement; Facts starts with the key "wanted", then one key per arm.
// FactsAfterCut repeats it per metric with a host cut; an empty hook answer leaves the command as it was.
type Item struct {
	ID          string                     `json:"id"`
	Group       string                     `json:"group,omitempty"`
	Family      string                     `json:"family,omitempty"`
	Title       string                     `json:"title,omitempty"`
	Note        string                     `json:"note,omitempty"`
	ExitCodes   Ordered[int]               `json:"exit_codes,omitempty"`
	Commands    Ordered[string]            `json:"commands,omitempty"`
	HookAnswers Ordered[string]            `json:"hook_answers,omitempty"`
	Metrics     Ordered[Ordered[*float64]] `json:"metrics"`
	// Means has the mean of the runs of an item, for a source that publishes them one by one; Metrics has their median.
	// With Runs there are no Means, and Metrics has the average of the runs that every side has.
	Means    Ordered[Ordered[*float64]] `json:"means,omitempty"`
	Outcomes Ordered[Ordered[*Count]]   `json:"outcomes,omitempty"`
	// Runs has every run of every side, for a recording whose sides were made in pairs.
	Runs          *Runs                 `json:"runs,omitempty"`
	Facts         Ordered[int]          `json:"facts,omitempty"`
	FactsByKind   Ordered[Ordered[int]] `json:"facts_by_kind,omitempty"`
	FactsAfterCut Ordered[Ordered[int]] `json:"facts_after_cut,omitempty"`
	// FactsShared counts, per view ("all" or a metric with a host cut) and per comparison ("a vs b"), what both sides show.
	FactsShared Ordered[Ordered[int]] `json:"facts_shared,omitempty"`
	// Answers were known before the test, and so was what is neither right nor wrong: Neutral. AnswersShown counts them per check, as Facts does, and AnswersShared per check and comparison.
	Answers       []Answer              `json:"answers,omitempty"`
	Neutral       []Answer              `json:"neutral,omitempty"`
	AnswersShown  Ordered[Ordered[int]] `json:"answers_shown,omitempty"`
	AnswersShared Ordered[Ordered[int]] `json:"answers_shared,omitempty"`
	// AnswersNamed counts per check and side the different things that a text names, and AnswersWrong those that are no right answer.
	AnswersNamed Ordered[Ordered[int]] `json:"answers_named,omitempty"`
	AnswersWrong Ordered[Ordered[int]] `json:"answers_wrong,omitempty"`
	Texts        Ordered[[]Text]       `json:"texts,omitempty"`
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

// Closed is the reason why the texts of an item with closed_texts are withheld.
const Closed = "comes from a project without a permissive licence"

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
	ID       string `json:"id"`
	Title    string `json:"title"`
	Short    string `json:"short,omitempty"`
	Note     string `json:"note,omitempty"`
	Question string `json:"question"`
	NoSaving string `json:"no_saving,omitempty"`
	Evidence string `json:"evidence"`
	Order    int    `json:"order"`
	Items    int    `json:"items"`
	// LeftOut is how many rounds of a recording count on no side, because a side loaded the library of its job from the internet.
	LeftOut   int            `json:"rounds_left_out,omitempty"`
	Harness   Harness        `json:"harness"`
	Standings []Standing     `json:"standings"`
	Verdicts  []IndexVerdict `json:"verdicts"`
}

// IndexVerdict is the deciding metric of one comparison; Label is the wording shown to a reader.
// Checked and Unchecked split it into the items with and without a quality check, when there are both.
type IndexVerdict struct {
	Arm     string `json:"arm"`
	Against string `json:"against"`
	// Tool names the tool of Arm, and Plain the way of an Arm that has none.
	Tool   string `json:"tool,omitempty"`
	Plain  string `json:"plain,omitempty"`
	Thesis string `json:"thesis"`
	Main   bool   `json:"main,omitempty"`
	Metric string `json:"metric"`
	// ToolRuns says in how many runs the tool of Arm was used at all, when somebody counted it.
	ToolRuns *ToolRuns `json:"tool_runs,omitempty"`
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
