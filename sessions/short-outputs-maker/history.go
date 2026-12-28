package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	lineRange   = `^\d+-\d+$`
	lineList    = `^\d+(, \d+)*$`
	letterPath  = `^(?i:[ABC]), [\w./@+=-]+$`
	nameDay     = `^[A-Z][a-z]+ [A-Z][a-z]+, \d{4}-\d\d-\d\d$`
	commitName  = `^[0-9a-f]{7,40}, [A-Z][a-z]+ [A-Z][a-z]+$`
	addedOrGone = `^(?i:added|removed)$`

	shortest = 12
	longest  = 90
)

var (
	hunk     = regexp.MustCompile(`^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@`)
	quotable = regexp.MustCompile("^[ -_a-~]+$")
	blamed   = regexp.MustCompile(`^(\^?[0-9a-f]+) (?:\S+ +)?\((.*?) +(\d{4}-\d\d-\d\d \d\d:\d\d:\d\d [+-]\d{4}) +(\d+)\)`)
)

type change struct {
	file, text string
	added      bool
	index      int
	block      int
}

func changes(text string) (out []change, times map[string]int) {
	times = map[string]int{}
	file, sign, index, in, block := "", byte(0), 0, false, 0
	for _, line := range rows(text) {
		switch {
		case strings.HasPrefix(line, "diff --git "):
			file, in, sign = "", false, 0
			continue
		case hunk.MatchString(line):
			in, sign = true, 0
			continue
		case !in && strings.HasPrefix(line, "--- a/"):
			file = strings.TrimPrefix(line, "--- a/")
			continue
		case !in && strings.HasPrefix(line, "+++ b/"):
			file = strings.TrimPrefix(line, "+++ b/")
			continue
		case !in || line == "" || line[0] == '\\':
			continue
		}
		body := strings.TrimSpace(line[1:])
		times[body]++
		if line[0] != '+' && line[0] != '-' {
			sign = 0
			continue
		}
		if line[0] != sign {
			sign, index, block = line[0], 0, block+1
		}
		out = append(out, change{file: file, text: body, added: sign == '+', index: index, block: block})
		index++
	}
	return out, times
}

const (
	trimmed   = `function trim(t) {gsub(/^[ \t\r]+|[ \t\r]+$/, "", t); return t} `
	walkPatch = trimmed + `/^diff --git / {f = ""; h = 0; next} ` +
		`/^@@ / {split($2, o, ","); split($3, n, ","); old = -o[1]; new = n[1] + 0; h = 1; next} ` +
		`!h {if ($1 == "---" || $1 == "+++") {if ($2 != "/dev/null") f = substr($2, 3)}; next} ` +
		`{s = substr($0, 1, 1); if (s == "\\") next; t = trim(substr($0, 2)); at = s == "-" ? old : new} `
	stepOn = ` {if (s != "+") old++; if (s != "-") new++}`
)

func places(commit, file, text string) string {
	return "git show " + commit + ":" + file + " | WANT=" + sq(text) + " awk '" + trimmed + `trim($0) == ENVIRON["WANT"] {print NR}'`
}

type patch struct {
	o        *Output
	old, new string
	all      []change
	usable   []change
	named    map[string]bool
}

func patchOf(o *Output, old, commit string) patch {
	all, times := changes(o.text)
	p := patch{o: o, old: old, new: commit, all: all, named: map[string]bool{}}
	for _, c := range all {
		if times[c.text] == 1 && len(c.text) >= shortest && len(c.text) <= longest && quotable.MatchString(c.text) && tidy(c.file) {
			p.usable = append(p.usable, c)
		}
	}
	return p
}

func (p patch) filter(keep func(change) bool) []change {
	return slices.DeleteFunc(slices.Clone(p.usable), func(c change) bool { return p.named[c.text] || !keep(c) })
}

func (c change) key() string { return c.file + "\x00" + c.text }

func (p patch) newNumber(n int) func() (Question, bool) {
	return func() (Question, bool) {
		asked := ""
		q, ok := pick(p.o, n, p.filter(func(c change) bool { return c.added && c.index > 0 }), change.key, func(c change) Question {
			asked = c.text
			return Question{
				Ask:  fmt.Sprintf("The commit adds the line `%s` to `%s`. Which line number does that line have in the new file?", c.text, c.file),
				Kind: asLines, Form: number,
				FromOutput: "FILE=" + sq(c.file) + " WANT=" + sq(c.text) + " awk '" + walkPatch +
					`s == "+" && f == ENVIRON["FILE"] && t == ENVIRON["WANT"] {print at}` + stepOn + "'",
				FromProject: places(p.new, c.file, c.text),
			}
		})
		p.named[asked] = true
		return q, ok
	}
}

func (p patch) blocks(added bool, least int) []change {
	size := map[int]int{}
	for _, c := range p.all {
		size[c.block]++
	}
	return p.filter(func(c change) bool { return c.added == added && c.index == 0 && size[c.block] >= least })
}

func (p patch) blockRange(n int, added bool, least int) func() (Question, bool) {
	kind, tense, age, sign, commit := "removed", "did the lines of this block have", "old", "-", p.old
	numbers := `-\([0-9]*\),\([0-9]*\) `
	if added {
		kind, tense, age, sign, commit = "added", "do the lines of this block have", "new", "+", p.new
		numbers = `-[0-9,]* +\([0-9]*\),\([0-9]*\) `
	}
	return func() (Question, bool) {
		asked := ""
		q, ok := pick(p.o, n, p.blocks(added, least), change.key, func(c change) Question {
			asked = c.text
			return Question{
				Ask:  fmt.Sprintf("In `%s`, one block of %s lines begins with `%s`. Which line numbers %s in the %s file? Write FIRST-LAST.", c.file, kind, c.text, tense, age),
				Kind: asLines, Form: lineRange,
				FromOutput: "FILE=" + sq(c.file) + " WANT=" + sq(c.text) + " awk '" + walkPatch +
					`s == "` + sign + `" && f == ENVIRON["FILE"] && t == ENVIRON["WANT"] {b = at; l = at; on = 1} ` +
					`on {if (s == "` + sign + `") l = at; else on = 0}` + stepOn + ` END {if (b) print b "-" l}'`,
				FromProject: "n=$(" + places(commit, c.file, c.text) + "); git diff -U0 " + p.old + " " + p.new + " -- " + c.file +
					` | sed -n 's/^@@ ` + numbers + `.*/\1 \2/p' | awk -v n="$n" '$1 == n {print $1 "-" $1 + $2 - 1}'`,
			}
		})
		p.named[asked] = true
		return q, ok
	}
}

const long = 5

func askBlocks(old, commit string) asker {
	return func(o *Output) []Question {
		p := patchOf(o, old, commit)
		return three(p.blockRange(1, false, long), p.blockRange(2, false, long), p.blockRange(3, false, long))
	}
}

func askNumbers(old, commit string) asker {
	return func(o *Output) []Question {
		p := patchOf(o, old, commit)
		return three(p.blockRange(1, false, long), p.blockRange(2, true, long), p.newNumber(3))
	}
}

func askDiff(old, commit string) asker {
	return func(o *Output) []Question {
		p := patchOf(o, old, commit)
		gone := p.filter(func(c change) bool { return !c.added && c.index > 0 })
		return three(
			p.blockRange(1, false, 3),
			p.newNumber(2),
			func() (Question, bool) {
				if len(gone) < 2 {
					return Question{}, false
				}
				return pick(o, 3, p.filter(func(c change) bool { return c.added && c.index > 0 }), change.key, func(c change) Question {
					t := sorted(o.key+" mix", append(sorted(o.key+" gone", gone, change.key)[:2:2], c), change.key)
					env := ""
					for i, name := range []string{"A", "B", "C"} {
						env += name + "=" + sq(t[i].text) + " "
					}
					each := `for (i = 1; i < 4; i++) {l = substr("ABC", i, 1); if (%s == ENVIRON[l]) print l ", " f}`
					return Question{
						Ask:  fmt.Sprintf("Which one of these lines was added, and to which file: A `%s`, B `%s` or C `%s`? Write LETTER, FILE.", t[0].text, t[1].text, t[2].text),
						Kind: asFields, Form: letterPath,
						FromOutput: env + "awk '" + walkPatch + `s == "+" {` + fmt.Sprintf(each, "t") + "}" + stepOn + "'",
						FromProject: "export " + env + "; git diff --name-only " + old + " " + commit + " | while read -r f; do git show " + commit +
							`:$f 2>/dev/null | awk -v f="$f" '` + trimmed + "{" + fmt.Sprintf(each, "trim($0)") + "}'; done",
					}
				})
			},
		)
	}
}

func askShow(old, commit string, second bool) asker {
	return func(o *Output) []Question {
		p := patchOf(o, old, commit)
		return three(
			func() (Question, bool) {
				return o.settle(Question{
					Ask:  "Who wrote this commit, and on which day? Write NAME, YYYY-MM-DD.",
					Kind: asFields, Form: nameDay,
					FromOutput: `awk '/^Author: / {sub(/^Author: */, ""); sub(/ *<.*/, ""); a = $0} ` +
						`/^Date: / && !d {m = (index("JanFebMarAprMayJunJulAugSepOctNovDec", $3) + 2) / 3; d = sprintf("%s-%02d-%02d", $6, m, $4)} ` +
						`END {print a ", " d}'`,
					FromProject: "git log -1 --format='%aN, %as' " + commit,
				})
			},
			p.newNumber(2),
			func() (Question, bool) {
				return pick(o, 3, p.filter(func(c change) bool { return c.index > 0 && c.added != second }), change.key, func(c change) Question {
					return Question{
						Ask:  fmt.Sprintf("Did the commit add or remove the line `%s` in `%s`? Answer added or removed.", c.text, c.file),
						Kind: asFields, Form: addedOrGone,
						FromOutput: "FILE=" + sq(c.file) + " WANT=" + sq(c.text) + " awk '" + walkPatch +
							`s ~ /[+-]/ && f == ENVIRON["FILE"] && t == ENVIRON["WANT"] {print s == "+" ? "added" : "removed"}'`,
						FromProject: "o=$(" + places(old, c.file, c.text) + " | wc -l); n=$(" + places(commit, c.file, c.text) +
							` | wc -l); case $o$n in 01) echo added ;; 10) echo removed ;; esac`,
					}
				})
			},
		)
	}
}

type origin struct{ commit, name, when string }

const (
	span      = 20
	short     = 7
	readBlame = `{c = $1; sub(/^\^/, "", c); c = substr(c, 1, 7); r = substr($0, index($0, "(") + 1); ` +
		`match(r, / +[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] /); a = substr(r, 1, RSTART - 1); split(substr(r, RSTART), w, " ")} `
)

func askBlame(tip, file string) asker {
	return func(o *Output) []Question {
		all := []origin{}
		for i, line := range rows(o.text) {
			m := blamed.FindStringSubmatch(line)
			if m == nil || m[4] != strconv.Itoa(i+1) {
				return nil
			}
			all = append(all, origin{strings.TrimPrefix(m[1], "^")[:short], m[2], m[3]})
		}
		again, starts, old := []string{}, []string{}, []string{}
		seen := map[string]bool{}
		for i, is := range all {
			begins := i == 0 || all[i-1].commit != is.commit
			if !begins && seen[is.commit] {
				again = append(again, strconv.Itoa(i+1))
			}
			if i > 0 && begins {
				seen[all[i-1].commit] = true
			}
			if i+span > len(all) || i%5 != 0 {
				continue
			}
			commits := map[string]int{}
			for _, one := range all[i : i+span] {
				commits[one.commit]++
			}
			if len(commits) < 3 {
				continue
			}
			old = append(old, strconv.Itoa(i+1))
			for commit, n := range commits {
				if n > 1 && n < 13 {
					starts = append(starts, strconv.Itoa(i+1)+" "+commit)
				}
			}
		}
		slices.Sort(starts)
		porcelain := "git blame --line-porcelain %s" + tip + " -- " + file + ` | awk '/^[0-9a-f]+ [0-9]+ [0-9]+/ {c = substr($1, 1, 7); n = $3} `
		return three(
			func() (Question, bool) {
				return pick(o, 1, again, itself, func(line string) Question {
					return Question{
						Ask:  fmt.Sprintf("Which commit does line %s come from, and who wrote it? Write the first seven letters of the commit and the name, as COMMIT, NAME.", line),
						Kind: asFields, Form: commitName,
						FromOutput:  "awk 'NR == " + line + " " + readBlame + "NR == " + line + ` {print c ", " a}'`,
						FromProject: fmt.Sprintf(porcelain, "-L "+line+","+line+" ") + `/^author / {print c ", " substr($0, 8)}'`,
					}
				})
			},
			func() (Question, bool) {
				return pick(o, 2, starts, itself, func(one string) Question {
					from, commit, _ := strings.Cut(one, " ")
					n, _ := strconv.Atoi(from)
					to := strconv.Itoa(n + span - 1)
					return Question{
						Ask:  fmt.Sprintf("Which of the lines %s to %s come from the commit that begins with `%s`? Give the line numbers, with commas between them.", from, to, commit),
						Kind: asLines, Form: lineList,
						FromOutput:  "awk '" + readBlame + "NR >= " + from + " && NR <= " + to + ` && c == "` + commit + `" {print NR}'`,
						FromProject: fmt.Sprintf(porcelain, "-L "+from+","+to+" ") + `/^author / && c == "` + commit + `" {print n}'`,
					}
				})
			},
			func() (Question, bool) {
				return pick(o, 3, old, itself, func(from string) Question {
					n, _ := strconv.Atoi(from)
					to := strconv.Itoa(n + span - 1)
					ends := " | sort -n | awk 'NR == 1 {m = $1} $1 == m {print $2}'"
					return Question{
						Ask:  fmt.Sprintf("Which one of the lines %s to %s is the oldest by its time? Give its line number.", from, to),
						Kind: asLines, Form: number,
						FromOutput: "awk '" + readBlame + "NR >= " + from + " && NR <= " + to +
							` {print w[1], w[2], w[3], NR}' | while read -r d t z n; do echo "$(date -d "$d $t $z" +%s) $n"; done` + ends,
						FromProject: fmt.Sprintf(porcelain, "-L "+from+","+to+" ") + "/^author-time / {print $2, n}'" + ends,
					}
				})
			},
		)
	}
}
