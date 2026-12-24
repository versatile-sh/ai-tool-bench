package session

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const personFile = "person.toml"

// Person is a customer played by a program: it answers from fixed facts and tells nothing that nobody asked for.
type Person struct {
	MaxTurns int `toml:"max_turns"`
	// Neutral answers a question that no fact fits, and Confirm a question that only asks for agreement.
	Neutral string `toml:"neutral"`
	Confirm string `toml:"confirm"`
	// Done answers the first message without a question; the session ends after the next message.
	Done  string `toml:"done"`
	Facts []Fact `toml:"facts"`
}

// Fact is one thing the person knows. A question asks for it when it has all words of one group of Asks and no word of Not.
// A word that ends in * stands for every word that begins like this.
type Fact struct {
	ID   string     `toml:"id"`
	Asks [][]string `toml:"asks"`
	Not  []string   `toml:"not"`
	Says string     `toml:"says"`
}

// The kinds of answers that give no fact.
const (
	NeutralAnswer = "neutral"
	ConfirmAnswer = "confirm"
)

// Exchange is one question and its answer; Gives lists the facts, or names the kind of answer.
type Exchange struct {
	Label    string   `json:"label,omitempty"`
	Question string   `json:"question"`
	Gives    []string `json:"gives"`
	Answer   string   `json:"answer"`
}

// Exchanged is one message of the agent and what the person said to it.
type Exchanged struct {
	Turn      int        `json:"turn"`
	Agent     string     `json:"agent"`
	Questions []Exchange `json:"questions"`
	Person    string     `json:"person"`
}

func (p Person) validate() error {
	if p.MaxTurns < 1 || p.Neutral == "" || p.Confirm == "" || p.Done == "" || len(p.Facts) == 0 {
		return errors.New("a person needs max_turns, neutral, confirm, done and facts")
	}
	seen := map[string]bool{NeutralAnswer: true, ConfirmAnswer: true}
	for _, f := range p.Facts {
		empty := slices.ContainsFunc(f.Asks, func(group []string) bool { return len(group) == 0 || slices.Contains(group, "") })
		if f.ID == "" || seen[f.ID] || f.Says == "" || len(f.Asks) == 0 || empty {
			return fmt.Errorf("the fact %q needs an id of its own, words that ask for it and an answer", f.ID)
		}
		for _, word := range slices.Concat(append(f.Asks, f.Not)...) {
			if parts := words.FindAllString(strings.TrimSuffix(word, "*"), -1); len(parts) != 1 {
				return fmt.Errorf("the fact %q asks for %q, which is not a single word", f.ID, word)
			}
		}
		seen[f.ID] = true
	}
	return nil
}

// Hear finds every question of a message and answers each one.
func (p Person) Hear(message string) []Exchange {
	out := []Exchange{}
	for _, q := range questions(message) {
		gives, says := p.know(q.text)
		if gives[0] == NeutralAnswer && q.request {
			continue
		}
		out = append(out, Exchange{Label: q.label, Question: q.text, Gives: gives, Answer: says})
	}
	return out
}

func (p Person) know(question string) (gives []string, says string) {
	in := words.FindAllString(strings.ToLower(question), -1)
	has := func(word string) bool {
		word = strings.ToLower(word)
		if start, open := strings.CutSuffix(word, "*"); open {
			return slices.ContainsFunc(in, func(w string) bool { return strings.HasPrefix(w, start) })
		}
		return slices.Contains(in, word)
	}
	answers := []string{}
	for _, f := range p.Facts {
		asks := func(group []string) bool {
			return !slices.ContainsFunc(group, func(word string) bool { return !has(word) })
		}
		if !slices.ContainsFunc(f.Not, has) && slices.ContainsFunc(f.Asks, asks) {
			gives, answers = append(gives, f.ID), append(answers, f.Says)
		}
	}
	switch {
	case len(gives) > 0:
		return gives, strings.Join(answers, " ")
	case agreement(question):
		return []string{ConfirmAnswer}, p.Confirm
	}
	return []string{NeutralAnswer}, p.Neutral
}

func say(answers []Exchange) string {
	if len(answers) == 1 && answers[0].Label == "" {
		return answers[0].Answer
	}
	lines := []string{}
	for _, a := range answers {
		to := a.Label
		if to == "" {
			to = "On \"" + shorter(a.Question, 60) + "\""
		}
		lines = append(lines, to+": "+a.Answer)
	}
	return strings.Join(lines, "\n")
}

func shorter(text string, most int) string {
	if utf8.RuneCountInString(text) <= most {
		return text
	}
	return "..." + strings.TrimSpace(string([]rune(text)[utf8.RuneCountInString(text)-most:]))
}

type question struct {
	label, text string
	request     bool
}

const fewWords = 5

var (
	words    = regexp.MustCompile(`[\pL\pN]+`)
	fence    = regexp.MustCompile("(?s)```.*?(?:```|$)")
	link     = regexp.MustCompile(`https?://\S+`)
	marks    = regexp.MustCompile("[*_`]{1,3}")
	heading  = regexp.MustCompile(`^#+\s+`)
	labelled = regexp.MustCompile(`^(?:[-*+]\s+)?((?:Q|Question )\d+|\d+)\s*[.):\-–—]+\s*`)
	bullet   = regexp.MustCompile(`^[-*+]\s+`)
	option   = regexp.MustCompile(`^(?:[-*+]\s+)?\(?[a-hA-H][.):]\s`)
	advice   = regexp.MustCompile(`(?i)(?:→|➜|->|=>|\b(?:my )?(?:recommendation|recommended(?: answer)?|suggestion|default|proposal)\s*:|\b(?:I|I'd|I would|we) (?:recommend|suggest|propose)\b)`)
	sentence = regexp.MustCompile(`[^.!?]*(?:[.!?]+[^\s.!?][^.!?]*)*[.!?]*\s*`)
	request  = regexp.MustCompile(`(?i)\b(?:please (?:confirm|tell|specify|clarify|choose|pick|approve|decide|share|review)|let me know (?:which|what|whether|how|if this|if that|if it|when you)|tell me (?:which|what|whether|how|if))\b`)
	agreeing = regexp.MustCompile(`(?i)\b(?:confirm(?:ed)?|agree(?:d)?|approve(?:d)?|approval|sign off|proceed|go ahead|shared understanding|looks? (?:good|right|correct|ok|okay)|sounds? (?:good|right)|makes? sense|happy with)\b|\b(?:right|correct|ok|okay)\s*\?|^(?:is|are|does|do|did) (?:this|that|it|these|those|everything|my|all)\b.*\b(?:right|correct|accurate|complete|match(?:es)?)\b`)
	choice   = regexp.MustCompile(`(?i)\bor\b`)
	wayOut   = regexp.MustCompile(`(?i)\bor\b[^?]*\b(?:change|changes|different|differently|missing|adjust\w*|anything|not|correct\w*|wrong|edit\w*)\b`)
)

func agreement(text string) bool {
	return agreeing.MatchString(text) && (!choice.MatchString(text) || wayOut.MatchString(text))
}

func questions(message string) []question {
	message = link.ReplaceAllString(fence.ReplaceAllString(message, "\n"), "")
	out := []question{}
	for _, b := range blocksOf(message) {
		text := b.text
		if at := advice.FindStringIndex(text); at != nil && at[0] > 0 {
			text = strings.TrimSpace(text[:at[0]])
		}
		if b.label != "" && (strings.HasPrefix(b.label, "Q") || strings.Contains(text, "?")) {
			out = append(out, question{label: b.label, text: strings.TrimSpace(text + " " + b.options)})
			continue
		}
		found := loose(text)
		if len(found) > 0 && b.options != "" {
			found[len(found)-1].text += " " + b.options
		}
		out = append(out, found...)
	}
	return out
}

func loose(text string) []question {
	out, before := []question{}, ""
	for _, s := range sentence.FindAllString(text, -1) {
		s = strings.TrimSpace(s)
		if !words.MatchString(s) {
			continue
		}
		asks, wants := strings.HasSuffix(s, "?"), request.MatchString(s)
		if asks || wants {
			full := s
			if len(words.FindAllString(s, -1)) < fewWords && before != "" {
				full = before + " " + s
			}
			out = append(out, question{text: full, request: !asks})
		}
		before = s
		if asks {
			before = ""
		}
	}
	return out
}

type block struct {
	label, text, options string
	bullet               bool
}

func blocksOf(message string) []block {
	out, title, open, gap := []block{}, "", false, false
	for line := range strings.Lines(message) {
		raw := strings.TrimSpace(line)
		text := strings.TrimSpace(marks.ReplaceAllString(heading.ReplaceAllString(raw, ""), ""))
		if text == "" {
			gap = true
			continue
		}
		inner := strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
		if open && gap {
			last := out[len(out)-1]
			open = last.label != "" && (inner || (strings.HasPrefix(last.label, "Q") && !strings.Contains(last.text, "?")))
		}
		gap = false
		label := labelled.FindStringSubmatch(text)
		isTitle := label == nil && !strings.Contains(text, "?") && (heading.MatchString(raw) || (strings.HasPrefix(raw, "**") && strings.HasSuffix(raw, "**")))
		if isTitle {
			title, open = text, false
			continue
		}
		asked := len(out) > 0 && strings.Contains(out[len(out)-1].text, "?")
		isOption := option.MatchString(text) || (bullet.MatchString(text) && !strings.Contains(text, "?"))
		if open && label == nil && asked && isOption && !advice.MatchString(out[len(out)-1].text) {
			out[len(out)-1].options = strings.TrimSpace(out[len(out)-1].options + " " + text)
			continue
		}
		ended := open && out[len(out)-1].bullet && !inner
		if open && label == nil && !bullet.MatchString(text) && !ended {
			out[len(out)-1].text += " " + text
			continue
		}
		b := block{bullet: bullet.MatchString(text), text: strings.TrimSpace(title + " " + bullet.ReplaceAllString(text, ""))}
		if label != nil {
			b = block{label: label[1], text: strings.TrimSpace(title + " " + text[len(label[0]):])}
		}
		out, title, open = append(out, b), "", true
	}
	return out
}
