package wording

import (
	_ "embed"
	"regexp"
	"strings"
	"unicode"
)

//go:embed common.txt
var commonList string

//go:embed seen.txt
var seenList string

//go:embed verbs.txt
var verbList string

var common, seen, verbs = list(commonList), list(seenList), list(verbList)

func list(text string) map[string]bool {
	out := map[string]bool{}
	for w := range strings.FieldsSeq(text) {
		out[w] = true
	}
	return out
}

// Mark is one trait of a request that a program can see.
type Mark struct {
	ID string
	// Says describes the trait for a table.
	Says string
	has  func(Text) bool
}

// Has reports whether a request has the trait.
func (m Mark) Has(t Text) bool { return m.has(t) }

func on(field func(Text) string, pattern string) func(Text) bool {
	p := regexp.MustCompile(pattern)
	return func(t Text) bool { return p.MatchString(field(t)) }
}

func typed(t Text) string { return t.Typed }
func whole(t Text) string { return t.Raw }

// Marks lists every trait that is counted, in the order of the tables.
var Marks = []Mark{
	{"small", "starts with a small letter", startsSmall},
	{"open", "ends without a full stop, question mark or exclamation mark", endsOpen},
	{"typo", "has a typing error or a missing apostrophe", func(t Text) bool { return len(Slips(t)) > 0 }},
	{"rough", "has at least two of these three", rough},
	{"note", "has no verb, so it is no full sentence", noVerb},
	{"lines", "is one single line", func(t Text) bool { return !strings.Contains(t.Raw, "\n") }},
	{"list", "has a list", on(typed, `(?m)^\s*(?:[-*•]|\d+[.)])\s+\S`)},
	{"heading", "has a heading", on(typed, `(?m)^\s*(?:#{1,4}\s+\S|\*\*[^*\n]+\*\*:?\s*$)`)},
	{"pasted", "has pasted code or a log", func(t Text) bool { return t.Pasted > 0 }},
	{"address", "has a web address", func(t Text) bool { return address.MatchString(t.Raw) }},
	{"file", "names a file or a folder", on(typed, `(?i)(?:^|[\s"'(\x60@])(?:[\w.-]+/)*[\w-]*\.(?:go|js|mjs|cjs|jsx|ts|tsx|py|rs|java|kt|kts|swift|rb|php|cs|cpp|cc|c|h|hpp|css|scss|html|vue|svelte|md|mdx|rst|txt|json|jsonc|ya?ml|toml|xml|lock|cfg|ini|conf|env|sh|ps1|bat|sql|csv|ipynb|proto|gradle|csproj|sln|props|dockerfile|nix|tf|lua|ex|exs|scala|dart)\b|(?:^|[\s"'(\x60])\.?\w[\w.-]*/[\w.-]+/[\w./-]+|\b(?:Dockerfile|Makefile|README|CHANGELOG|AGENTS|CLAUDE)\b`)},
	{"name", "names a function, a type or another piece of code", namesCode},
	{"example", "gives an example", on(whole, `(?i)\b(?:for example|for instance|e\.?g\b|examples?:|such as|like this|like so|something like|similar to|same as)`)},
	{"rule", "states a rule (must, never, only, do not, make sure)", on(typed, `(?i)\b(?:must|never|always|don'?t|do not|should not|shouldn'?t|make sure|ensure|avoid|without|only|no need|keep (?:the|it|all)|instead of)\b`)},
	{"tests", "asks for tests, or to run them", on(typed, `(?i)\b(?:add|write|create|run|include|update|extend|implement|with|need|have|make|ensure|improve|generate|check)\b[^.\n]{0,50}\btests?\b|\btests?\b[^.\n]{0,20}\b(?:pass|green|too|as well)\b`)},
	{"format", "says how the answer must look", on(typed, `(?i)\b(?:(?:in|as|into) (?:a |an |one |the )?(?:json|markdown|csv|tabular|bullet\w*|table|(?:numbered |short )?list|sentence|single line)\b|be (?:brief|concise|short)|concisely|briefly|in one (?:line|word|sentence)|in the (?:following )?form(?:at)?\b|(?:answer|reply|respond) (?:only|with|in)\b|high[- ]level (?:overview|summary))`)},
	{"question", "asks a question", on(typed, `\?`)},
	{"please", "says please or thanks", on(typed, `(?i)\b(?:please|pls|plz|thanks|thank you|thx)\b`)},
	{"person", "says I, we, my or our", on(typed, `\b(?:[Ii]|[Ii]'?m|[Ii]'?ve|[Ww]e|[Mm]y|[Oo]ur|[Uu]s|me)\b`)},
	{"reason", "gives a reason or tells what went wrong", on(typed, `(?i)\b(?:because|since|so that|as it|currently|right now|fail(?:s|ed|ing)?|error|broken|doesn'?t|does not|isn'?t|not working|wrong|crash\w*|bug)\b`)},
}

var (
	codeName = regexp.MustCompile("`[^`\n]+`|\\b[a-z]+[A-Z]\\w*|\\b[A-Z][a-z]+[A-Z]\\w*|\\b\\w+_\\w+|\\b\\w+\\(\\)")
	brands   = list("GitHub GitLab JavaScript TypeScript DevOps PostgreSQL YouTube LinkedIn macOS iOS iPhone iPad OpenAI ChatGPT DeepSeek NuGet MySQL WordPress PowerShell")
)

func namesCode(t Text) bool {
	for _, name := range codeName.FindAllString(address.ReplaceAllString(t.Typed, " "), -1) {
		if !brands[name] {
			return true
		}
	}
	return false
}

func startsSmall(t Text) bool {
	for _, r := range t.Typed {
		if unicode.IsLetter(r) {
			return unicode.IsLower(r)
		}
	}
	return false
}

func endsOpen(t Text) bool {
	return t.Typed != "" && !strings.ContainsAny(string(t.Typed[len(t.Typed)-1]), `.?!`)
}

func rough(t Text) bool {
	n := 0
	for _, yes := range []bool{startsSmall(t), endsOpen(t), len(Slips(t)) > 0} {
		if yes {
			n++
		}
	}
	return n > 1
}

func noVerb(t Text) bool {
	for _, w := range t.Words {
		w = strings.ToLower(strings.ReplaceAll(w, "’", "'"))
		if verbs[w] || strings.HasSuffix(w, "n't") || strings.HasSuffix(w, "'re") || strings.HasSuffix(w, "'s") || strings.HasSuffix(w, "'m") {
			return false
		}
		for _, end := range []string{"s", "es", "ed", "d", "ing"} {
			stem, cut := strings.CutSuffix(w, end)
			if cut && len(stem) > 2 && (verbs[stem] || verbs[stem+"e"]) {
				return false
			}
		}
	}
	return len(t.Words) > 0
}

var bare = list("dont doesnt didnt cant wont isnt arent wasnt couldnt shouldnt wouldnt havent hasnt thats im ive youre theres")

// Slips returns the words that look like typing errors: rare, and one letter away from a common word.
func Slips(t Text) []string {
	out := []string{}
	for i, w := range t.Words {
		if i == 0 {
			w = strings.ToLower(w)
		}
		if bare[w] {
			out = append(out, w)
			continue
		}
		if len(w) < 5 || len(w) > 20 || seen[w] || common[w] || strings.IndexFunc(w, func(r rune) bool { return r < 'a' || r > 'z' }) >= 0 {
			continue
		}
		if near(w) {
			out = append(out, w)
		}
	}
	return out
}

func near(w string) bool {
	hit := func(other string) bool { return common[other] && len(other) > 3 }
	for i := range len(w) {
		if i > 0 && i < len(w)-1 && hit(w[:i]+w[i+1:]) {
			return true
		}
		if i+1 < len(w) && w[i] != w[i+1] && hit(w[:i]+string(w[i+1])+string(w[i])+w[i+2:]) {
			return true
		}
		for c := byte('a'); c <= 'z'; c++ {
			if i > 0 && hit(w[:i]+string(c)+w[i:]) || i > 0 && i < len(w)-1 && c != w[i] && hit(w[:i]+string(c)+w[i+1:]) {
				return true
			}
		}
	}
	return false
}
