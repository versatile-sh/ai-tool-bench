package main

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/sessions/graphify-lib/source"
)

var (
	outside   = regexp.MustCompile(`(?i)\b(?:top.?level|module.?level|module scope|module body|module itself|file itself|(?:on|at|when|during) (?:the )?(?:import|load|module|file)\w*|outside (?:of )?(?:any|a|every|all) functions?|not (?:in|inside) (?:of )?(?:a|any) function|router setup|directly in the (?:module|file))\b`)
	building  = regexp.MustCompile(`(?i)\bconstruct|\binit|\bcreat|\binstanti|\bnew\b`)
	free      = regexp.MustCompile(`(?i)\b(?:free|top.?level|plain|standalone|public|package.level|module.level)\b`)
	several   = regexp.MustCompile(`(?i)\b(both|two|2|three|3|all)\s+(?:of\s+)?(?:the\s+)?[\s*` + quote + `]*$`)
	kindAfter = regexp.MustCompile(`(?i)^(?:\(\))?[\s*` + quote + `]*(?:function|method|helper|fn|func|component|constructor)\b`)
	builders  = []string{"__init__", "constructor", "new", "New"}
	sizes     = map[string]int{"both": 2, "two": 2, "2": 2, "three": 3, "3": 3, "all": 3}
)

type judge struct {
	Facts
	index  source.Index
	denied func(string) bool
	all    []line
	answer string
	// parts has the needed functions first, then the free ones, the target and the wrong ones.
	parts []Function
	// direct has the functions that mention the target, and above these and their callers.
	direct, above map[string]bool
}

func (f Function) called(clause string, said token) bool {
	switch {
	case slices.Contains(f.Other, said.name), f.Name != "" && said.name == f.Name, f.Also != "" && said.name == f.Also:
		return true
	case f.Name == "" || f.Owner == "":
		return false
	case slices.Contains(builders, f.Name) && said.name == f.Owner:
		return building.MatchString(clause) || coded(clause, said) || item(clause, said)
	}
	return strings.EqualFold(said.name, f.Name) && len(words(clause, f.Owner)) > 0
}

func (f Function) qualified(owner string) bool {
	if f.Owner != "" {
		return strings.EqualFold(owner, f.Owner)
	}
	stem := strings.TrimSuffix(path.Base(f.File), path.Ext(f.File))
	return owner == stem || owner == path.Base(path.Dir(f.File)) || strings.Contains("/"+f.File, "/"+strings.ReplaceAll(owner, "_", "-")+"/")
}

func filter(parts []Function, from []int, keep func(Function) bool) []int {
	var out []int
	for _, i := range from {
		if keep(parts[i]) {
			out = append(out, i)
		}
	}
	return out
}

func besides(clause string, said []token, one token) string {
	out := []byte(clause)
	for _, other := range said {
		if other != one && other.owner != "" {
			copy(out[other.start:other.end], strings.Repeat(" ", other.end-other.start))
		}
	}
	return string(out)
}

func fileOf(clause string, said token) []string {
	var out []string
	if found := fileBefore.FindStringSubmatch(clause[:said.start]); found != nil {
		out = append(out, found[1])
	}
	if found := fileAfter.FindStringSubmatch(clause[said.end:]); found != nil {
		out = append(out, found[1])
	}
	return out
}

func alone(clause string, said token) bool {
	return coded(clause, said) || item(clause, said) || kindAfter.MatchString(clause[said.end:]) || len(fileOf(clause, said)) > 0
}

func (j *judge) resolve(l line, clause string, said []token, one token) []int {
	var out []int
	for i, f := range j.parts {
		if f.called(clause, one) {
			out = append(out, i)
		}
	}
	if len(out) == 0 {
		return nil
	}
	if one.owner != "" {
		own := filter(j.parts, out, func(f Function) bool { return f.qualified(one.owner) })
		if len(own) == 0 && j.index.Functions[one.full()] {
			return nil
		}
		if len(own) > 0 {
			out = own
		}
	}
	if files := fileOf(clause, one); len(files) > 0 {
		out = filter(j.parts, out, func(f Function) bool {
			return slices.ContainsFunc(files, func(said string) bool { return sameFile(said, f.File) })
		})
	}
	if len(out) > 1 {
		rest := besides(clause, said, one)
		for _, sign := range []func(Function) bool{
			func(f Function) bool { return f.numbered(l) },
			func(f Function) bool { return one.owner == "" && f.Owner != "" && len(words(rest, f.Owner)) > 0 },
			func(f Function) bool { return one.owner == "" && f.Owner == "" && free.MatchString(rest) },
			func(f Function) bool { return f.here(l) },
		} {
			if some := filter(j.parts, out, sign); len(some) > 0 {
				out = some
			}
		}
	}
	return filter(j.parts, out, func(f Function) bool {
		return !f.Plain && !slices.Contains(f.Other, one.name) || one.owner != "" && f.qualified(one.owner) || alone(clause, one)
	})
}

func (j *judge) spots(n int, l line, clause string) []int {
	var out []int
	said := tokens(clause, j.index.Functions)
	for _, one := range said {
		if !refused(clause, one) && slices.Contains(j.resolve(l, clause, said, one), n) {
			out = append(out, one.start)
		}
	}
	return out
}

func words(text, name string) []int {
	var out []int
	for from := 0; name != ""; {
		at := strings.Index(text[from:], name)
		if at < 0 {
			break
		}
		start, end := from+at, from+at+len(name)
		if (start == 0 || !part(text[start-1])) && (end == len(text) || !part(text[end])) {
			out = append(out, start)
		}
		from = end
	}
	return out
}

func part(c byte) bool {
	return c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

func (j *judge) needed(resolved []int) []int {
	var out []int
	for _, i := range resolved {
		if i < len(j.Need) {
			out = append(out, i)
		}
	}
	return out
}

func (j *judge) named() []bool {
	out := make([]bool, len(j.Need))
	unclear := map[string]int{}
	entries := map[string]map[int]int{}
	for _, l := range j.all {
		if l.refused {
			continue
		}
		for i, f := range j.Need {
			out[i] = out[i] || !j.denied(l.text) && (f.numbered(l) || f.Name == "" && j.module(f, l))
		}
		for n, clause := range l.clauses {
			if j.denied(clause) {
				continue
			}
			here := map[string]int{}
			said := tokens(clause, j.index.Functions)
			for _, one := range said {
				if refused(clause, one) {
					continue
				}
				found := j.needed(j.resolve(l, clause, said, one))
				if len(found) == 1 {
					out[found[0]] = true
				}
				if len(found) < 2 {
					continue
				}
				name := j.Need[found[0]].Name
				count := 1
				if many := several.FindStringSubmatch(clause[:one.start]); many != nil {
					count = sizes[strings.ToLower(many[1])]
				}
				here[name] += count
				if n == 0 && l.listed {
					if entries[name] == nil {
						entries[name] = map[int]int{}
					}
					entries[name][l.block]++
					unclear[name] = max(unclear[name], entries[name][l.block])
				}
			}
			for name, count := range here {
				unclear[name] = max(unclear[name], count)
			}
		}
	}
	j.byType(out)
	for name, count := range unclear {
		var left []int
		for i, f := range j.Need {
			if f.Name == name && !out[i] {
				left = append(left, i)
			}
		}
		for _, i := range left {
			out[i] = count >= len(left)
		}
	}
	return out
}

func (j *judge) byType(named []bool) {
	for i, f := range j.Need {
		if named[i] || f.Owner == "" || !slices.ContainsFunc(j.all, func(l line) bool { return !l.refused && len(words(l.text, f.Name)) > 0 }) {
			continue
		}
		named[i] = slices.ContainsFunc(j.all, func(l line) bool {
			return !l.refused && slices.ContainsFunc(l.clauses, func(clause string) bool {
				said := tokens(clause, j.index.Functions)
				rest := besides(clause, said, token{})
				return !j.denied(clause) && slices.ContainsFunc(said, func(one token) bool {
					return one.name == f.Owner && one.owner == "" && !refused(clause, one) && (len(words(rest, f.Name)) > 0 || item(clause, one))
				})
			})
		})
	}
}

func (j *judge) module(f Function, l line) bool {
	if outside.MatchString(l.text) {
		return true
	}
	bare := strings.TrimSuffix(path.Base(f.File), path.Ext(f.File))
	named := !l.above && f.here(l) || regexp.MustCompile("[/`]"+regexp.QuoteMeta(bare)+`\b`).MatchString(l.text)
	for i, o := range j.Need {
		if o.Name != "" && o.File == f.File && len(j.spots(i, l, l.text)) > 0 {
			return false
		}
	}
	return named
}

func open(f Facts, index source.Index, answer string) *judge {
	names := []string{f.Target.Name}
	if f.Kind != "callers" {
		for _, one := range f.Need {
			names = append(names, one.Name)
		}
	}
	j := &judge{Facts: f, index: index, denied: denials(names), answer: correct(answer, f, index.Words)}
	j.parts = slices.Concat(f.Need, f.Free, []Function{f.Target}, f.Wrong)
	j.all = read(j.answer, j.denied)
	j.direct, j.above = j.related(1), j.related(levelsAbove)
	return j
}

func decide(f Facts, index source.Index, answer string) Judged {
	j := open(f, index, answer)
	out := Judged{Ordered: true}
	for i, good := range j.named() {
		if between := f.Kind != "path" || i > 0 && i < len(f.Need)-1; between && !good {
			out.Missing = append(out.Missing, f.Need[i].String())
		}
	}
	out.Faults = slices.Concat(j.strays(), j.levels(), j.relations())
	if f.Kind == "path" {
		out.Ordered = j.ordered()
	}
	return out
}
