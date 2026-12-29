package result

// BestSchema names the form of results/best.json; a change that breaks a reader gets a new number.
const BestSchema = "ai-tool-bench-best/1"

// The kinds of a Best; an invented one exists only in tests of programs that read it.
const (
	Measured = "measured"
	Invented = "invented"
)

// WholeJobs is the board of the tests in which an agent does a whole job.
const WholeJobs = "Whole jobs"

// The states of a Choice. A NamedLoss is never called by itself: only a user who accepts the loss in words turns it on.
const (
	On        = "on"
	Off       = "off"
	NamedLoss = "named_loss"
)

// The reasons of a Choice, in the order in which the rule asks. Only Proven switches a tool on, and WithLoss is the reason of a NamedLoss.
const (
	Mixed       = "mixed"
	FewExamples = "too-few"
	FirstPart   = "first-part"
	NoSaving    = "no-saving"
	NoQuality   = "no-quality"
	Fragile     = "fragile"
	SimplerWay  = "simpler-way"
	ByLuck      = "luck"
	LosesJobs   = "loses-in-whole-jobs"
	Candidate   = "candidate"
	JobsNotHeld = "not-held-in-whole-jobs"
	BetterSide  = "better-side"
	FewerRight  = "ours-fewer-right"
	NotBeside   = "ours-not-beside"
	Waiting     = "ours-waits"
	WithLoss    = "named-loss"
	Proven      = "proven"
)

// What a way of ours can wait for.
const (
	ForARecording = "second recording"
	ForAPerson    = "person"
)

// Reasons lists every reason in the order in which the rule asks, so the last one of a function came furthest.
func Reasons() []string {
	return []string{Mixed, FewExamples, FirstPart, NoSaving, NoQuality, Fragile, SimplerWay, ByLuck, LosesJobs, Candidate, JobsNotHeld, FewerRight, NotBeside, BetterSide, Waiting, WithLoss, Proven}
}

// Best is results/best.json: for each function that a tool was tested on, whether to call the tool, and why.
// It holds names and states and never a command.
type Best struct {
	Schema string `json:"schema"`
	// Version changes with every result that the file is made from.
	Version string `json:"version"`
	Kind    string `json:"kind"`
	From    string `json:"from"`
	// Recorded is the day of the newest recording in the file, as YYYY-MM-DD.
	Recorded string `json:"recorded,omitempty"`
	// Questions is how many choices had enough examples to be tested; all of them are corrected together.
	Questions int `json:"questions"`
	// Reasons are all reasons in the order in which the rule asks.
	Reasons []string `json:"reasons"`
	// Missing says in words what no choice of this file rests on, because nobody measured it yet.
	Missing []string `json:"missing,omitempty"`
	Choices []Choice `json:"choices"`
	// Plain are the ways without any tool, judged by the same rule and corrected together with the choices.
	Plain []Choice `json:"plain,omitempty"`
	// Sentences are texts for the personal instructions. Only whole jobs can prove one; all else is as for a tool.
	Sentences []Choice `json:"sentences,omitempty"`
	// Pasted are ways to shorten a text that a person hands over. The whole job with that text decides, and not the single text.
	Pasted []Choice `json:"pasted,omitempty"`
}

// Choice is one tool in one test, compared with the side without a tool; a missing number is null.
// Function is absent when the test mixes several of them, and then it says nothing about a single one.
type Choice struct {
	Test     string `json:"test"`
	Function string `json:"function,omitempty"`
	Side     string `json:"side"`
	// Plain names the way of a choice that has no tool, and then the three fields of a tool are absent.
	Plain string `json:"plain,omitempty"`
	// Sentence is the text of a choice about the instructions, word for word as it was recorded.
	Sentence string `json:"sentence,omitempty"`
	// Asks says in plain words what an add-on asks the agent to do; such a choice has a tool and no function.
	Asks string `json:"asks,omitempty"`
	// Pasted names the test and the side that measured on single texts what this way leaves out.
	Pasted string `json:"pasted,omitempty"`
	// Pages is the one kind of page that the choice is about, and empty when it is about every page.
	Pages string `json:"pages,omitempty"`
	// Ours marks a way of our own. FewerRight, NotBeside and Waiting are asked of such a way only.
	Ours bool `json:"ours,omitempty"`
	// Waits is what a way of ours waits for, also while another reason keeps it off. Then it is never on.
	Waits       string `json:"waits,omitempty"`
	Tool        string `json:"tool,omitempty"`
	ToolVersion string `json:"tool_version,omitempty"`
	Input       string `json:"input,omitempty"`
	// ToolHash is the hash of the download or the commit of the tool that was measured.
	ToolHash string   `json:"tool_hash,omitempty"`
	Families []string `json:"families"`
	// Examples counts the independent ones that the change comes from.
	Examples int `json:"examples"`
	// Metric is what the change is about, such as tokens or the cost of a job.
	Metric    string      `json:"metric"`
	Against   string      `json:"against"`
	ChangePct *float64    `json:"change_pct"`
	CI95Pct   *[2]float64 `json:"ci95_pct"`
	// TotalChangePct compares the sums over all items of the test, where a long one weighs more. No state rests on it.
	TotalChangePct *float64 `json:"total_change_pct"`
	// CorrectedP is the coin test of the weakest comparison that the choice rests on, corrected for all questions of the file.
	CorrectedP *float64 `json:"corrected_p"`
	State      string   `json:"state"`
	Reason     string   `json:"reason"`
	Why        string   `json:"why"`
	// Behind is the side that this one does not beat, for the reasons simpler-way, better-side and ours-not-beside.
	Behind string `json:"behind,omitempty"`
	// Check names what got worse or is not proven, for the reasons no-quality, loses-in-whole-jobs and not-held-in-whole-jobs.
	Check string `json:"check,omitempty"`
	// WholeJobs is a test in which Claude did whole jobs with this version of the tool.
	WholeJobs string `json:"whole_jobs,omitempty"`
	// Right counts the right jobs in WholeJobs, or in Test when that is a complete recording with Claude itself.
	Right *Right `json:"right,omitempty"`
	// Loss names what the single output leaves out, and Saving is what whole jobs cost less; both only for a NamedLoss.
	Loss   *Loss   `json:"loss,omitempty"`
	Saving *Saving `json:"saving,omitempty"`
	// ConfirmedBy is another test of the same function that proves the same without a shared family.
	ConfirmedBy string `json:"confirmed_by,omitempty"`
	AddedMs     *Added `json:"added_ms"`
	// NotCounted is a cost of the tool that no number of this test holds.
	NotCounted string `json:"not_counted,omitempty"`
	// Kinds are the kinds of item of the test; one that is off takes a part away from a choice that is on.
	Kinds []Kind `json:"kinds,omitempty"`
}

// Right says how many whole jobs were right with a way and without it, by the first check of the recording Test.
type Right struct {
	Test    string `json:"test"`
	With    int    `json:"with"`
	Without int    `json:"without"`
	// Of is how many jobs were checked on each side.
	Of int `json:"of"`
}

// Loss is what somebody accepts who turns a NamedLoss on: Words holds the whole of it in one sentence without a full stop.
type Loss struct {
	Words string `json:"words"`
	Parts []Lost `json:"parts"`
}

// Lost counts the facts of one kind that are not in the output any more.
type Lost struct {
	Kind string `json:"kind"`
	Lost int    `json:"lost"`
	Of   int    `json:"of"`
}

// Saving is the lower price of whole jobs, proven by one complete recording. It holds for the jobs that Jobs names and for no others.
type Saving struct {
	Test      string      `json:"test"`
	Metric    string      `json:"metric"`
	ChangePct float64     `json:"change_pct"`
	CI95Pct   *[2]float64 `json:"ci95_pct"`
	// TotalChangePct compares the sums over all jobs.
	TotalChangePct float64 `json:"total_change_pct"`
	Examples       int     `json:"examples"`
	// Title is that of the recording. It says how the agent came to the text, for example that the page was pasted.
	Title string `json:"title"`
	Jobs  string `json:"jobs"`
}

// Kind is one kind of item inside a test. It is on only when the whole choice is on and the saving is proven for this kind too.
type Kind struct {
	Name string `json:"name"`
	// Items counts all items of the kind, Better those with a smaller value than the side without a tool.
	Items  int `json:"items"`
	Better int `json:"better"`
	// Examples counts the independent ones that the change comes from.
	Examples   int         `json:"examples"`
	ChangePct  *float64    `json:"change_pct"`
	CI95Pct    *[2]float64 `json:"ci95_pct"`
	CorrectedP *float64    `json:"corrected_p"`
	State      string      `json:"state"`
}

// Added is the time that a tool adds to one call, over the examples of a test: the middle one and the 95% value.
type Added struct {
	Median float64 `json:"median"`
	P95    float64 `json:"p95"`
}
