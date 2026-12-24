package main

import (
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	quote        = "`"
	file         = `[\w@./+-]*\w\.(?:go|tsx?|jsx?|mjs|vue|rs|py)\b`
	more         = `(?:\s*(?:[,/+&–-]|and)\s*(?:L|:|lines? )?\d+)*`
	object       = `^[\s*` + quote + `]*(?:$|[.,;:)|]|(?:(?:by|of|to|from|in) )?(?:it|this|that|them|these|any|either|here|at all|the (?:function|method|helper|code|change|target)|[\w.:]*(?:`
	remark       = `\([^()]*\)`
	longestRange = 300
)

var (
	fileName = regexp.MustCompile(file)
	number   = regexp.MustCompile(`(?i)(?::|#L|\bL|\blines?[\s:]+)\d+` + more)
	attached = regexp.MustCompile(`(?i)(` + file + `)[\s*(\[:#@L` + quote + `]{1,4}(?:lines? )?\d+` + more)
	digits   = regexp.MustCompile(`(\d+)(?:\s*[-–]\s*L?(\d+))?`)

	deny          = regexp.MustCompile(`(?i)(?:\b(?:not|never|nor)\b|\b(?:does|do|did|is|are|was|were|wo|ca)n['’]?t\b)[^.;\n]{0,40}?\b(?:call(?:s|ed|ing|er|ers)?|us(?:es|ed|ing|e)|affected|reach(?:es|ed)?|involved|touch(?:es|ed)?|related|go(?:es)? through|need(?:s|ed)?)\b|\bunrelated\b|\bunlike\b|\bfalse (?:match|positive|hit)|\bonly (?:in )?(?:a |the )?(?:comment|mention)`)
	verb          = regexp.MustCompile(`(?i)(?:call\w*|us(?:es|ed|ing|e)|need\w*|reach\w*|touch\w*|through)$`)
	indirect      = regexp.MustCompile(`(?i)\bdirect|\bitself\b`)
	headline      = regexp.MustCompile(`(?i)^[#\s*_]*(?:not|unrelated|false)\b|\bdifferent (?:function|method|one)s?\b|\bsame name\b`)
	refusedBefore = regexp.MustCompile(`(?i)\b(?:not|no|except|excluding|minus|unlike|skip|ignore|without)(?:\s+(?:in|by|the|for|also))?[\s:*` + quote + `]*$`)
	refusedAfter  = regexp.MustCompile(`(?i)^(?:\(\))?[\s*` + quote + `]*[:=(–-]?\s*(?:(?:no|not|nope)\s*(?:$|[,;.)|])|no (?:calls?|callers?|use|usage|hit)\b|not (?:a call|affected|used|related|involved|it)\b)`)

	sentence   = regexp.MustCompile(`[.;!?]\s+|,?\s+(?:but|whereas|while)\s+`)
	lead       = regexp.MustCompile(`^\s*(?:[-*+•]\s+|\d+[.)]\s+|\|\s*)`)
	rule       = regexp.MustCompile(`^\s*\|?[\s:|-]*-[\s:|-]*$`)
	itemBefore = regexp.MustCompile(`(?i)(?:^|[,;|:/+&>←→⟶⟵(-]|\b(?:and|plus|then|or|by|in|from|via|through|callers?|are|is|direct|indirect|both|functions?|methods?|also|calls?)\s)[\s*` + quote + `]*(?:\d+[.)]\s*)?$`)
	itemAfter  = regexp.MustCompile(`(?i)^[\s*` + quote + `]*(?:$|[.,;|:/+&<>←→⟶⟵()=–-]|(?:and|plus|then|or|calls?|too|also|function|method|in|which|uses?)\b)`)
	listBefore = regexp.MustCompile(`(?i)(?:^|[,;|:/+&]|\b(?:and|plus|or)\s)[\s*` + quote + `]*$`)
	listAfter  = regexp.MustCompile(`(?i)^(?:\(\))?[\s*` + quote + `]*(?:` + remark + `)?\s*(?:$|[,;|/+&.]|(?:and|plus|or)\b)`)
	qualified  = regexp.MustCompile(`[A-Za-z_]\w*(?:(?:\.|::|#)[A-Za-z_]\w*)*`)
	ofType     = regexp.MustCompile(`(?i)^(?:\(\))?[\s*` + quote + `]*\(?(?:of|in|from|on)?\s*(?:the )?(?:class |type |struct )?[\s*` + quote + `]*$`)
	withType   = regexp.MustCompile(`^[\s*` + quote + `]*(?:\||:|['’]s)?[\s*` + quote + `]*$`)
	fileAfter  = regexp.MustCompile(`^(?:\(\))?[\s*` + quote + `]*(?:\(|in |from |at |—|–|-|:|\|)?[\s*` + quote + `(|]*(` + file + `)`)
	fileBefore = regexp.MustCompile(`(` + file + `)(?:[:#]L?\d+(?:-\d+)?)?[\s*` + quote + `|:–—-]*$`)
)

type line struct {
	text    string
	clauses []string
	// near is the file that this line names, or the last one above it.
	near  []string
	above bool
	// refused is true below a line such as "These do not call it:".
	refused bool
	// under is the last heading above this line.
	under string
	// block numbers the lists and paragraphs of an answer; header is true for the first row of a table, title for a heading.
	block, depth          int
	listed, header, title bool
}

func read(answer string, denied func(string) bool) []line {
	var out []line
	var last []string
	refused, block, under := false, 0, ""
	for text := range strings.Lines(strings.ReplaceAll(answer, "\r", "")) {
		one := line{text: strings.TrimRight(text, "\n")}
		plain := strings.TrimSpace(one.text)
		first := lead.FindString(one.text)
		one.listed = first != "" && plain != ""
		if !one.listed && plain != "" {
			one.title = strings.HasPrefix(plain, "#") || strings.HasPrefix(plain, "**") && strings.HasSuffix(plain, "**") || strings.HasSuffix(strings.TrimRight(plain, "*_ "), ":")
			refused = one.title && !indirect.MatchString(plain) && (denied(plain) || headline.MatchString(plain))
			if one.title {
				under = plain
			}
		}
		if one.title || plain != "" && len(out) > 0 && out[len(out)-1].listed != one.listed || plain == "" && len(out) > 0 && !out[len(out)-1].listed {
			block++
		}
		one.block, one.depth = block, len(one.text)-len(strings.TrimLeft(one.text, " \t"))
		if one.listed && rule.MatchString(one.text) && len(out) > 0 {
			out[len(out)-1].header = true
		}
		one.refused, one.under = refused, under
		one.clauses = sentence.Split(one.text[len(first):], -1)
		one.clauses[0] = first + one.clauses[0]
		if found := fileName.FindAllString(one.text, -1); len(found) > 0 {
			one.near, last = found, found[len(found)-1:]
		} else {
			one.near, one.above = last, true
		}
		if plain != "" {
			out = append(out, one)
		}
	}
	return out
}

func denials(names []string) func(string) bool {
	quoted := make([]string, 0, len(names))
	for _, name := range names {
		if name != "" {
			quoted = append(quoted, regexp.QuoteMeta(name))
		}
	}
	about := regexp.MustCompile(`(?i)` + object + strings.Join(quoted, "|") + `))(?:\W|$))`)
	return func(clause string) bool {
		return slices.ContainsFunc(deny.FindAllStringIndex(clause, -1), func(at []int) bool {
			said, rest := clause[at[0]:at[1]], clause[at[1]:]
			if indirect.MatchString(said) || indirect.MatchString(rest[:min(len(rest), 24)]) {
				return false
			}
			return !verb.MatchString(said) || about.MatchString(rest)
		})
	}
}

type token struct {
	start, end  int
	owner, name string
}

func (t token) full() string {
	if t.owner == "" {
		return t.name
	}
	return t.owner + "." + t.name
}

func tokens(clause string, functions map[string]bool) []token {
	hidden := fileName.ReplaceAllStringFunc(clause, func(said string) string { return strings.Repeat(" ", len(said)) })
	var out []token
	for _, at := range qualified.FindAllStringIndex(hidden, -1) {
		parts := strings.FieldsFunc(hidden[at[0]:at[1]], func(r rune) bool { return r == '.' || r == ':' || r == '#' })
		one := token{start: at[0], end: at[1], name: parts[len(parts)-1]}
		if len(parts) > 1 {
			one.owner = parts[len(parts)-2]
		}
		if last := len(out) - 1; last >= 0 && one.owner == "" {
			before, between := out[last], clause[out[last].end:one.start]
			if functions[before.name+"."+one.name] && withType.MatchString(between) {
				out[last] = token{before.start, one.end, before.name, one.name}
				continue
			}
			if before.owner == "" && functions[one.name+"."+before.name] && ofType.MatchString(between) {
				out[last] = token{before.start, one.end, one.name, before.name}
				continue
			}
		}
		out = append(out, one)
	}
	return out
}

func refused(clause string, said token) bool {
	return refusedBefore.MatchString(clause[:said.start]) || refusedAfter.MatchString(clause[said.end:])
}

func coded(clause string, said token) bool {
	return said.start > 0 && strings.ContainsRune("`.:", rune(clause[said.start-1])) || said.end < len(clause) && strings.ContainsRune("`(", rune(clause[said.end]))
}

func item(clause string, said token) bool {
	return itemBefore.MatchString(clause[:said.start]) && itemAfter.MatchString(clause[said.end:])
}

func sameFile(said, whole string) bool {
	said = strings.TrimPrefix(strings.TrimLeft(said, "./"), "work/repo/")
	if path.Base(said) != path.Base(whole) {
		return false
	}
	parts := strings.Split(whole, "/")
	for _, one := range strings.Split(said, "/") {
		if strings.Trim(one, ".") == "" {
			continue
		}
		at := slices.Index(parts, one)
		if at < 0 {
			return false
		}
		parts = parts[at+1:]
	}
	return true
}

func (f Function) here(l line) bool {
	return slices.ContainsFunc(l.near, func(said string) bool { return sameFile(said, f.File) })
}

func (f Function) numbered(l line) bool {
	said := ""
	for _, found := range attached.FindAllStringSubmatch(l.text, -1) {
		if sameFile(found[1], f.File) {
			said += " ; " + strings.TrimPrefix(found[0], found[1])
		}
	}
	if said == "" && f.here(l) {
		said = strings.Join(number.FindAllString(l.text, -1), " ; ")
	}
	return slices.ContainsFunc(digits.FindAllStringSubmatch(said, -1), func(pair []string) bool {
		from, err := strconv.Atoi(pair[1])
		if err != nil {
			return false
		}
		to, err := strconv.Atoi(pair[2])
		if err != nil || to < from || to-from > longestRange {
			return f.From <= from && from <= f.To || slices.Contains(f.Calls, from)
		}
		return from <= f.To && f.From <= to
	})
}
