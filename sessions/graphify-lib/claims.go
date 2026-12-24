package main

import (
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/sessions/graphify-lib/source"
)

const levelsAbove = 3

const (
	between    = `(?:and|plus|also|as well as|or|then|the|both|functions?|methods?|in|at|from|lines?)`
	kindOfCall = `(?:calls?|invokes?|runs?|uses?|needs?|reach(?:es)?|depends? on)`
	filler     = `(?:which|that|and|then|this|it|one|function|method|also|directly|itself|in turn|finally|only|again|later|too|as well)`
	place      = `(?:\(\))?[\s*` + quote + `]*(?:` + remark + `|(?:in|from|at)\s+[` + quote + `*]*` + file + `[` + quote + `*]*(?:[:#]L?\d+)?)?[\s*` + quote + `,;.]*`
)

var (
	inList     = regexp.MustCompile(`(?i)^(?:[\s,;*&+/|>→←⟶⟵()` + quote + `]|->|<-|\b` + between + `\b|[:#]L?\d+(?:-\d+)?|` + file + `|\bL?\d+\b|` + remark + `)*$`)
	chained    = regexp.MustCompile(`^(?:\(\))?[\s*` + quote + `]*(?:` + remark + `|(?:in )?[` + quote + `]*` + file + `[` + quote + `]*(?::\d+)?)?[\s*` + quote + `]*(?:→|⟶|->|=>|←|⟵|<-|>|<)[\s*` + quote + `]*$`)
	headBefore = regexp.MustCompile(`(?i)^(?:[\s*|` + quote + `]*(?:\d+|direct|indirect|level \d|` + file + `(?:[:#]L?\d+(?:-\d+)?)?)[\s*` + quote + `]*(?:[|:–—-]|\s))*[\s*|` + quote + `]*(?:` + between + `\s+)*[\s*` + quote + `]*$`)
	onlyEntry  = regexp.MustCompile(`(?i)^(?:[\s,;*|.()–—:-]|` + quote + `|` + remark + `|[:#]L?\d+(?:-\d+)?|\bL?\d+\b|\b` + between + `\b|` + file + `)*$`)
	calling    = regexp.MustCompile(`(?i)^` + place + `(?:` + filler + `[\s,]+)*(?:calls?|invokes?|runs?)\s+(?:(?:the|into|directly|function|method)\s+)*[\s*` + quote + `]*$`)
	calledBy   = regexp.MustCompile(`(?i)^` + place + `(?:(?:` + filler + `|is|are|gets)[\s,]+)*(?:called|invoked|used|run) (?:only |directly )?(?:by|from|in)\s+(?:(?:the|function|method)\s+)*[\s*` + quote + `]*$`)
	claims     = regexp.MustCompile(`(?i)^` + place + `(?:` + filler + `[\s,]+)*` + kindOfCall + `\s+(?:(?:it|this|that|them|the (?:function|method|helper|target))\b|[\s*` + quote + `]*([\w.:]+))`)
	distant    = regexp.MustCompile(`(?i)\bindirect|\bvia\b|\bthrough\b|\babove\b|\bup\b|\bupper\b|\bcallers? of\b|\btheir callers?\b|\b(?:called|used|reached|run) (?:by|from|in)\b|\bwhich\b|\bin turn\b|\btransitiv|\bchain\b|←|→|<-|->|\bdepend|\baffect|\btests?\b`)

	directLabel = `(?:the\s+)?\bdirect(?:ly)?(?:\s+(?:callers?|calls?|users?|uses?))?|(?:level|step|layer)\s*(?:1|one)|first (?:level|step)`
	upperLabel  = `\bindirect(?:ly)?(?:\s+(?:callers?|calls?|users?|uses?))?|(?:level|step|layer)\s*(?:2|two)|second (?:level|step)|callers? of (?:those|these|them|the callers?)|their callers?`
	label       = regexp.MustCompile(`(?i)(?:(` + directLabel + `)|(` + upperLabel + `))\s*(?:\([^)]*\))?[*_` + quote + `\s]*(?::|=|—|–|-\s|$)`)
	inner       = regexp.MustCompile(`[a-z0-9][A-Z]|\w_\w`)
)

func (j *judge) related(levels int) map[string]bool {
	out := map[string]bool{}
	from := slices.Concat(j.Need, j.Free, []Function{j.Target})
	if levels == 1 {
		from = []Function{j.Target}
	}
	if j.Kind == "path" {
		from = j.Need[:1]
		for name := range j.index.Functions {
			after := j.index.Mentions(j.Target.full(), source.Bare(name))
			for i, step := range j.Need {
				for _, next := range j.Need[i+1:] {
					after = after || j.index.Mentions(step.full(), source.Bare(name)) && j.index.Mentions(name, next.Name)
				}
			}
			if after {
				out[name], out[source.Bare(name)] = true, true
			}
		}
	}
	var names []string
	for _, one := range from {
		if one.Name != "" {
			names = append(names, one.Name)
		}
	}
	for name := range j.index.Above(names, levels) {
		out[name] = true
	}
	return out
}

type entry struct {
	token
	parts []int
	bad   bool
}

func (j *judge) wrong(l line, clause string, said []token, one token) bool {
	found := j.resolve(l, clause, said, one)
	if last := len(j.parts) - len(j.Wrong); len(found) > 0 {
		return found[0] >= last
	}
	for _, f := range j.parts[:len(j.parts)-len(j.Wrong)] {
		if f.Name != "" && (one.name == f.Name || one.name == f.Also) && !(one.owner != "" && j.index.Functions[one.full()]) || f.Owner == one.name {
			return false
		}
	}
	fine := j.above
	if j.Kind == "callers" && !distant.MatchString(clause+" "+l.under) {
		fine = j.direct
	}
	if fine[one.full()] || one.owner == "" && fine[one.name] {
		return false
	}
	marked := coded(clause, one)
	if j.index.Defined[one.name] > 0 && (one.owner == "" || j.index.Functions[one.full()]) {
		return marked || inner.MatchString(strings.Trim(one.name, "_")) || item(clause, one)
	}
	return marked && len(one.name) >= shortestName && !j.index.Words[one.name] && one.owner == "" && inner.MatchString(one.name)
}

func (j *judge) entries(l line, clause string) []entry {
	var out []entry
	said := tokens(clause, j.index.Functions)
	for _, one := range said {
		if refused(clause, one) {
			continue
		}
		found, bad := j.resolve(l, clause, said, one), j.wrong(l, clause, said, one)
		if len(found) > 0 || bad {
			out = append(out, entry{one, found, bad})
		}
	}
	return out
}

type head struct {
	line
	name         string
	needed, only bool
	bad          bool
}

func (j *judge) strays() []string {
	var out []string
	var heads []head
	pardoned := j.pardoned()
	for _, l := range j.all {
		if l.refused || l.header || l.title {
			continue
		}
		for n, clause := range l.clauses {
			if j.denied(clause) {
				continue
			}
			said := j.entries(l, clause)
			out = append(out, j.inRuns(clause, said)...)
			for _, one := range said {
				if found := claims.FindStringSubmatch(clause[one.end:]); one.bad && found != nil && (found[1] == "" || strings.HasSuffix(found[1], j.Target.Name)) {
					out = append(out, one.full()+" does not call it")
				}
			}
			if len(said) == 0 || n > 0 {
				continue
			}
			one, rest := said[0], clause[said[0].end:]
			if first := strings.TrimPrefix(clause[:one.start], lead.FindString(clause)); headBefore.MatchString(first) && (l.listed || onlyEntry.MatchString(rest)) {
				heads = append(heads, head{l, one.full(), len(j.needed(one.parts)) > 0, onlyEntry.MatchString(rest), one.bad})
			}
		}
	}
	out = append(out, j.inLists(heads)...)
	return slices.DeleteFunc(out, func(fault string) bool {
		name, _, _ := strings.Cut(fault, " ")
		return pardoned[name]
	})
}

func (j *judge) pardoned() map[string]bool {
	out := map[string]bool{}
	for _, l := range j.all {
		for _, clause := range l.clauses {
			for _, one := range tokens(clause, j.index.Functions) {
				if l.refused || refused(clause, one) || j.denied(clause) {
					out[one.full()] = true
				}
			}
		}
	}
	return out
}

func (j *judge) inRuns(clause string, said []entry) []string {
	var out []string
	joins := inList
	if j.Kind == "path" {
		joins = chained
	}
	for from := 0; from < len(said); {
		to := from + 1
		for to < len(said) && joins.MatchString(clause[said[to-1].end:said[to].start]) {
			to++
		}
		run := said[from:to]
		if slices.ContainsFunc(run, func(one entry) bool { return len(j.needed(one.parts)) > 0 }) {
			for _, one := range run {
				if one.bad {
					out = append(out, one.full()+" stands in the list")
				}
			}
		}
		from = to
	}
	return out
}

func (j *judge) inLists(heads []head) []string {
	var out []string
	for i, h := range heads {
		if !h.bad {
			continue
		}
		beside := func(o head) bool { return o.needed && o.block == h.block && o.depth == h.depth }
		before, after := slices.ContainsFunc(heads[:i], beside), slices.ContainsFunc(heads[i+1:], beside)
		if j.Kind == "path" && h.only {
			before = before || slices.ContainsFunc(heads[:i], func(o head) bool { return o.needed && o.block == h.block && o.depth <= h.depth })
			after = after || slices.ContainsFunc(heads[i+1:], func(o head) bool { return o.needed && o.block == h.block && o.depth >= h.depth })
		}
		if before && after || j.Kind != "path" && (before || after) {
			out = append(out, h.name+" is an entry of the list")
		}
	}
	return out
}

func (j *judge) mentions(user, used Function) bool {
	name := user.Name
	if user.Owner != "" && j.index.Functions[user.full()] {
		name = user.full()
	}
	return j.index.Mentions(name, used.Name) || used.Also != "" && j.index.Mentions(name, used.Also)
}

func (j *judge) relations() []string {
	var out []string
	target := len(j.Need) + len(j.Free)
	for _, l := range j.all {
		said := slices.DeleteFunc(j.entries(l, l.text), func(one entry) bool {
			return len(one.parts) != 1 || one.parts[0] >= len(j.Need) && one.parts[0] != target
		})
		for i := 1; i < len(said) && !l.refused; i++ {
			a, b, text := j.parts[said[i-1].parts[0]], j.parts[said[i].parts[0]], l.text[said[i-1].end:said[i].start]
			if a.full() == b.full() || a.Name == "" || b.Name == "" {
				continue
			}
			switch {
			case calling.MatchString(text) && !j.mentions(a, b):
				out = append(out, a.full()+" does not call "+b.full())
			case calledBy.MatchString(text) && !j.mentions(b, a):
				out = append(out, b.full()+" does not call "+a.full())
			case chained.MatchString(text) && !j.mentions(a, b) && !j.mentions(b, a):
				out = append(out, "neither of "+a.full()+" and "+b.full()+" calls the other")
			}
		}
	}
	return out
}

func (j *judge) levels() []string {
	if j.Kind == "path" {
		return nil
	}
	var out []string
	section, under := 0, 0
	for _, l := range j.all {
		marks := label.FindAllStringSubmatchIndex(l.text, -1)
		if len(marks) == 0 {
			if section > 0 && !l.header && !l.title && l.listed && (under == 0 || under == l.block) {
				under = l.block
				out = append(out, j.wrongLevel(l, l.text, section)...)
			} else if !l.listed || l.block != under {
				section = 0
			}
			continue
		}
		for i, at := range marks {
			end := len(l.text)
			if i+1 < len(marks) {
				end = marks[i+1][0]
			}
			here := 1
			if at[4] >= 0 {
				here = 2
			}
			if strings.TrimSpace(strings.Trim(l.text[at[1]:end], "*_"+quote)) == "" {
				section, under = here, 0
				continue
			}
			out = append(out, j.wrongLevel(l, l.text[at[1]:end], here)...)
		}
	}
	return out
}

func (j *judge) wrongLevel(l line, text string, level int) []string {
	var out []string
	last := -1
	for _, one := range j.entries(l, text) {
		before := text[max(last, 0):one.start]
		if last < 0 && !headBefore.MatchString(strings.TrimPrefix(before, lead.FindString(before))) || last >= 0 && (!inList.MatchString(before) || l.listed && strings.ContainsAny(before, "→←><()")) {
			break
		}
		last = one.end
		if len(one.parts) != 1 || one.parts[0] >= len(j.Need) {
			continue
		}
		f := j.Need[one.parts[0]]
		direct := j.Kind == "callers" || j.mentions(f, j.Target)
		upper := slices.ContainsFunc(j.Need, func(o Function) bool { return o.Name != "" && o.full() != f.full() && j.mentions(f, o) })
		if level == 1 && !direct {
			out = append(out, f.full()+" does not call it directly")
		}
		if level == 2 && direct && !upper {
			out = append(out, f.full()+" calls it directly")
		}
	}
	return out
}
