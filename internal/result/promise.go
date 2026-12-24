package result

// Promise is something the project of a tool says about every command. Pattern finds the note about a cut,
// Suffix completes the command in that note, and Except has the reason for each item that is not asked.
type Promise struct {
	Name    string   `json:"name"`
	Arm     string   `json:"arm"`
	Check   string   `json:"check"`
	Words   string   `json:"words"`
	Where   string   `json:"where"`
	Pattern string   `json:"pattern,omitempty"`
	Suffix  string   `json:"suffix,omitempty"`
	Kinds   []string `json:"kinds,omitempty"`
	Groups  []string `json:"groups,omitempty"`

	Except map[string]string `json:"except,omitempty"`
}

// Promised is a promise with the number of commands that kept it, out of those it is about.
// Broken names the items that did not.
type Promised struct {
	Promise
	Count
	Broken []string `json:"broken"`
}
