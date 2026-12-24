package usage

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

// Session is one recorded session: who ran it, on which issue, and its events as JSON.
type Session struct {
	Issue, Agent, Model, Trajectory string
}

// Fields are the names of these values in the files of the sessions, in the same order.
var Fields = []string{"instance_id", "scaffold", "canonical_model", "trajectory"}

// Counts holds in how many sessions each thing occurs; it holds no text of a session but names of programs and their messages.
type Counts struct {
	Sessions int `json:"sessions"`
	Issues   int `json:"issues"`
	Agents   int `json:"agents"`
	Models   int `json:"models"`
	// Looks counts how often one of the kinds of command that show something ran, and Cut how often its output ended in head or tail.
	Looks int `json:"commands_that_show"`
	Cut   int `json:"of_these_into_head_or_tail"`
	// Commands counts the sessions that ran a kind of command.
	Commands map[string]int `json:"commands"`
	// Pipes counts the sessions that showed a command whose output another one reads, as "grep | head".
	Pipes map[string]int `json:"pipes"`
	// Failures counts the sessions that showed a command without its normal result, as "grep: exit 2: no such file".
	Failures map[string]int `json:"failures"`
	// Quiet counts the sessions where a command that ended well said something or nothing at all.
	Quiet map[string]int `json:"quiet"`
	// ByAgent has the same count of the commands that show something for each agent alone.
	ByAgent map[string]*Agent `json:"by_agent"`
}

// Agent holds how many sessions one agent has, and in how many of them it ran each kind of command that shows something.
type Agent struct {
	Sessions int            `json:"sessions"`
	Commands map[string]int `json:"commands"`
}

// Counter adds up sessions, one at a time.
type Counter struct {
	counts         Counts
	issues, models map[string]bool
}

// NewCounter returns a counter that has seen no session.
func NewCounter() *Counter {
	return &Counter{
		counts: Counts{Commands: map[string]int{}, Pipes: map[string]int{}, Failures: map[string]int{}, Quiet: map[string]int{}, ByAgent: map[string]*Agent{}},
		issues: map[string]bool{}, models: map[string]bool{},
	}
}

type seen struct {
	commands, pipes, failures, quiet map[string]bool
	looks, cut                       int
}

// Add counts one session.
func (c *Counter) Add(s Session) error {
	var trajectory struct {
		Events []event `json:"events"`
	}
	if err := json.Unmarshal([]byte(s.Trajectory), &trajectory); err != nil {
		return fmt.Errorf("session %d: %w", c.counts.Sessions+1, err)
	}
	c.counts.Sessions++
	c.issues[s.Issue] = true
	c.models[s.Model] = true
	found := &seen{commands: map[string]bool{}, pipes: map[string]bool{}, failures: map[string]bool{}, quiet: map[string]bool{}}
	calls := map[any]string{}
	for _, e := range trajectory.Events {
		switch input, ok := e.Input.(map[string]any); {
		case e.Type == "tool_call" && ok:
			if line, is := Line(input); is {
				found.ran(line)
				calls[key(e.ID)] = line
			}
		case e.Type == "tool_result":
			if line, is := calls[key(e.ID)]; is {
				delete(calls, key(e.ID))
				found.ended(line, e)
			}
		}
	}
	c.counts.apart(s.Agent, found.commands)
	c.counts.Looks += found.looks
	c.counts.Cut += found.cut
	tally(c.counts.Commands, found.commands)
	tally(c.counts.Pipes, found.pipes)
	tally(c.counts.Failures, found.failures)
	tally(c.counts.Quiet, found.quiet)
	return nil
}

func (c Counts) apart(agent string, commands map[string]bool) {
	a := c.ByAgent[agent]
	if a == nil {
		a = &Agent{Commands: map[string]int{}}
		c.ByAgent[agent] = a
	}
	a.Sessions++
	for name := range commands {
		if slices.Contains(looks, name) || slices.Contains(leftOut, name) {
			a.Commands[name]++
		}
	}
}

func key(id any) any {
	switch id.(type) {
	case []any, map[string]any:
		return fmt.Sprint(id)
	}
	return id
}

func tally(into map[string]int, found map[string]bool) {
	for name := range found {
		into[name]++
	}
}

func (s *seen) ran(line string) {
	for _, pipeline := range Pipelines(WithoutHereDocuments(line)) {
		name, ok := Name(pipeline[0])
		if !ok {
			continue
		}
		s.commands[name] = true
		if !slices.Contains(looks, name) {
			continue
		}
		s.looks++
		if last, _ := Name(pipeline[len(pipeline)-1]); len(pipeline) > 1 && (last == "head" || last == "tail") {
			s.cut++
		}
	}
}

func (s *seen) ended(line string, e event) {
	pipelines := Pipelines(WithoutHereDocuments(line))
	for _, pipeline := range pipelines {
		if name, _ := Name(pipeline[0]); len(pipeline) > 1 && slices.Contains(looks, name) {
			reader, _ := Name(pipeline[1])
			s.pipes[name+" | "+reader] = true
		}
	}
	kind, ok := alone(pipelines)
	if !ok {
		return
	}
	a, ran := e.read()
	if !ran {
		return
	}
	if way, failed := failure(kind, a, e.Status); failed {
		s.failures[way] = true
	}
	for _, said := range quiet(kind, a, e.Status) {
		s.quiet[said] = true
	}
}

// Counts returns what was counted so far.
func (c *Counter) Counts() Counts {
	out := c.counts
	out.Issues, out.Agents, out.Models = len(c.issues), len(c.counts.ByAgent), len(c.models)
	return out
}

// The smallest numbers that the choice of the commands of the cases looked at.
const (
	OftenIn   = 100
	FewestEnd = 5
)

// Chosen keeps what the cases chose from: commands and pipes of at least 1 in OftenIn sessions, endings of FewestEnd.
func (c Counts) Chosen() Counts {
	often := (c.Sessions + OftenIn - 1) / OftenIn
	c.Commands, c.Pipes = atLeast(c.Commands, often), atLeast(c.Pipes, often)
	c.Failures, c.Quiet = atLeast(c.Failures, FewestEnd), atLeast(c.Quiet, FewestEnd)
	return c
}

func atLeast(all map[string]int, fewest int) map[string]int {
	out := maps.Clone(all)
	maps.DeleteFunc(out, func(_ string, n int) bool { return n < fewest })
	return out
}
