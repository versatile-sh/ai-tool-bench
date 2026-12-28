package main

import (
	"fmt"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	aboutWords  = "words"
	aboutNumber = "number"
	aboutPath   = "whole path"

	leastNames  = 1_500
	leastFound  = 800
	leastJoined = 2_000
	dashes      = "; echo ---; "
	noCommand   = "false"

	oneDay    = `^\d{4}-\d\d-\d\d$`
	oneLetter = `^(?i:[AMD])$`

	mostSource = 300_000
	mostFiles  = 1_500
	mixes      = 60
	shown      = 60
	leastLines = 30
)

var (
	hitLine   = regexp.MustCompile(`^([\w./@+=-]+):(\d+):(.*)$`)
	statLine  = regexp.MustCompile(`^ ([\w@+=-][\w./@+=-]*) +\| +(\d+) [+-]+$`)
	oneWord   = regexp.MustCompile(`\w+`)
	compound  = regexp.MustCompile(`^([a-z]+[A-Z][A-Za-z]+|[A-Z][a-z]+[A-Z][A-Za-z]+|[A-Za-z]+(_[A-Za-z]+)+)$`)
	firstSign = regexp.MustCompile(`^[A-Za-z0-9(<{\[/#@$]`)
)

type uses struct{ lines, files int }

type forms struct {
	files []string
	known map[string]map[string]int
	seen  string
}

func (f *forms) under(dir string) []string {
	return slices.DeleteFunc(slices.Clone(f.files), func(file string) bool { return !strings.HasPrefix(file, dir+"/") })
}

func (f *forms) words(file string) map[string]int {
	if have, ok := f.known[file]; ok {
		return have
	}
	out := map[string]int{}
	raw, err := os.ReadFile(file)
	if err == nil && len(raw) < mostSource && utf8.Valid(raw) {
		for line := range strings.Lines(string(raw)) {
			all := oneWord.FindAllString(line, -1)
			slices.Sort(all)
			for _, word := range slices.Compact(all) {
				if len(word) > 5 && len(word) < 31 && compound.MatchString(word) {
					out[word]++
				}
			}
		}
	}
	f.known[file] = out
	return out
}

func (f *forms) word(dir string, fits func(uses) bool) string {
	inside := f.under(dir)
	if len(inside) > mostFiles {
		return ""
	}
	all := map[string]uses{}
	for _, file := range inside {
		for word, n := range f.words(file) {
			all[word] = uses{all[word].lines + n, all[word].files + 1}
		}
	}
	some := slices.DeleteFunc(slices.Sorted(maps.Keys(all)), func(word string) bool { return !fits(all[word]) })
	if len(some) == 0 {
		return ""
	}
	return sorted("word "+dir, some, itself)[0]
}

func forHits(u uses) bool { return u.lines >= 25 && u.lines <= 150 && u.files > 3 }

func forNames(u uses) bool { return u.files >= 12 && u.files <= 300 }

func forFew(u uses) bool { return u.lines >= 12 && u.lines <= 40 && u.files > 2 }

func (f *forms) with(dir string, fits func(uses) bool, command func(word string) string) string {
	if word := f.word(dir, fits); word != "" {
		return command(word)
	}
	return noCommand
}

func (f *forms) keep(ask asker) asker {
	return func(o *Output) []Question {
		first, _, _ := strings.Cut(o.text, "\n")
		if strings.TrimSpace(first) == "" || strings.TrimRight(o.text, " \t\r\n")+"\n" != o.text {
			return nil
		}
		out := ask(o)
		if len(out) == 3 {
			f.seen += o.text
		}
		return out
	}
}

func inTurn(turn int, kinds ...search) search {
	out := kinds[turn%len(kinds)]
	for i := range kinds[1:] {
		out.or = append(out.or, kinds[(turn+i+1)%len(kinds)])
	}
	return out
}

func newForms(folders, files, commits []string, _ string, turn int) []search {
	f := &forms{files: files, known: map[string]map[string]int{}}
	hits := func(name, command string) search {
		return search{
			name: name, least: least, order: folders,
			command: func(dir string) string {
				return f.with(dir, forHits, func(word string) string { return fmt.Sprintf(command, word, dir) })
			},
			ask: func(dir string) asker { return f.keep(askHits(f.word(dir, forHits))) },
		}
	}
	log := func(name string, many int, stat string) search {
		return search{
			name: name, least: least, order: commits,
			command: func(c string) string { return logOf(many, stat, c) },
			ask:     func(c string) asker { return f.keep(askLog(logOf(many, "", c), stat != "")) },
		}
	}
	logs := 0
	if turn%3 == 2 {
		logs = 1
	}
	return []search{
		inTurn(turn, hits("grep", "grep -rn %s %s"), hits("git grep", "git grep -n %s -- %s"), hits("rg", "rg -n %s %s")),
		inTurn(logs, log("git log", 10, ""), log("git log --stat", 6, "--stat ")),
		inTurn(turn,
			search{
				name: "git ls-files", least: leastNames, order: folders,
				command: func(dir string) string { return "git ls-files " + dir },
				ask:     func(dir string) asker { return f.keep(askNames(dir, "")) },
			},
			search{
				name: "grep -l", least: leastFound, order: folders,
				command: func(dir string) string {
					return f.with(dir, forNames, func(word string) string { return "grep -rl " + word + " " + dir })
				},
				ask: func(dir string) asker { return f.keep(askNames(dir, f.word(dir, forNames))) },
			}),
		f.joined(folders, commits, turn),
	}
}

func logOf(many int, stat, commit string) string {
	return fmt.Sprintf("git log -n %d %s%s", many, stat, cut(commit))
}

func readable(text string) bool {
	return len(text) >= shortest && len(text) <= longest && quotable.MatchString(text) && firstSign.MatchString(text) &&
		!strings.Contains(text, `"`) && !strings.Contains(text, "**") && !strings.Contains(text, "  ") && !strings.HasSuffix(text, ".")
}

func exactly(text string) string { return "^" + regexp.QuoteMeta(text) + "$" }

func once(text string) map[string]bool {
	times, out := map[string]int{}, map[string]bool{}
	for _, line := range rows(text) {
		if m := hitLine.FindStringSubmatch(line); m != nil {
			line = m[3]
		}
		line = strings.TrimSpace(line)
		times[line]++
		out[line] = times[line] == 1
	}
	return out
}

type hit struct {
	file, line, text string
	later            bool
}

func hitsIn(text string) (out []hit, all bool) {
	all = true
	for _, row := range rows(text) {
		m := hitLine.FindStringSubmatch(row)
		if m == nil {
			all = false
			continue
		}
		out = append(out, hit{m[1], m[2], strings.TrimSpace(m[3]), len(out) > 0 && out[len(out)-1].file == m[1]})
	}
	return out, all
}

func (h hit) key() string { return h.file + ":" + h.line }

func textAt(h hit) Question {
	return Question{
		Ask:  fmt.Sprintf("What does line %s of `%s` say? Give the whole line, without the spaces in front of it.", h.line, h.file),
		Kind: asSet, Form: exactly(h.text), About: aboutWords,
		FromOutput:  "awk -v p=" + sq(h.key()+":") + " 'index($0, p) == 1 {print substr($0, length(p) + 1)}'",
		FromProject: "sed -n " + sq(h.line+"p") + " " + h.file,
	}
}

func fileWith(h hit) Question {
	want := "WANT=" + sq(h.text) + " awk '" + trimmed
	return Question{
		Ask:  fmt.Sprintf("Which file has the line `%s`? Give its whole path.", h.text),
		Kind: asSet, Form: oneName, About: aboutWords,
		FromOutput:  want + `match($0, /:[0-9]+:/) && trim(substr($0, RSTART + RLENGTH)) == ENVIRON["WANT"] {print substr($0, 1, RSTART - 1)}'`,
		FromProject: "find " + path.Dir(h.file) + " -type f -exec env " + want + `trim($0) == ENVIRON["WANT"] {print FILENAME}' {} + | sort -u`,
	}
}

func askHits(word string) asker {
	return func(o *Output) []Question {
		all, clean := hitsIn(o.text)
		if !clean {
			return nil
		}
		single, many, taken := once(o.text), map[string]int{}, map[string]bool{}
		for _, h := range all {
			many[h.file]++
		}
		ask := func(n int, keep func(hit) bool, q func(hit) Question) func() (Question, bool) {
			return func() (Question, bool) {
				file := ""
				left := slices.DeleteFunc(slices.Clone(all), func(h hit) bool { return taken[h.file] || !tidy(h.file) || !keep(h) })
				got, ok := pick(o, n, left, hit.key, func(h hit) Question {
					file = h.file
					return q(h)
				})
				taken[file] = true
				return got, ok
			}
		}
		return three(
			ask(1, func(h hit) bool { return h.later && readable(h.text) }, textAt),
			ask(2, func(h hit) bool { return single[h.text] && readable(h.text) }, fileWith),
			ask(3, func(h hit) bool { return !h.later && many[h.file] > 1 && many[h.file] < 8 }, func(h hit) Question {
				return Question{
					Ask:  fmt.Sprintf("On which lines of `%s` does `%s` stand? Give the line numbers, with commas between them.", h.file, word),
					Kind: asLines, Form: lineList, About: aboutNumber,
					FromOutput:  "awk -v p=" + sq(h.file+":") + ` 'index($0, p) == 1 {split(substr($0, length(p) + 1), r, ":"); print r[1]}'`,
					FromProject: "awk -v w=" + sq(word) + " 'index($0, w) {print NR}' " + h.file,
				}
			}),
		)
	}
}

type written struct {
	id, subject string
	files       []string
}

func commitsIn(text string) (out []written) {
	message := false
	for _, row := range rows(text) {
		if id, ok := strings.CutPrefix(row, "commit "); ok && !strings.Contains(id, " ") && len(id) > letter {
			out, message = append(out, written{id: id}), false
			continue
		}
		if len(out) == 0 {
			continue
		}
		last := &out[len(out)-1]
		if text, ok := strings.CutPrefix(row, "    "); ok && !message {
			last.subject, message = text, true
		}
		if m := statLine.FindStringSubmatch(row); m != nil {
			last.files = append(last.files, m[1])
		}
	}
	return out
}

func (w written) name() string { return w.id }

const theCommit = "/^commit [0-9a-f]+$/ {on = index($2, w) == 1} "

func subjectOf(w written) Question {
	return Question{
		Ask:  fmt.Sprintf("What is the first line of the message of commit `%s`?", cut(w.id)),
		Kind: asSet, Form: exactly(w.subject), About: aboutWords,
		FromOutput:  "awk -v w=" + cut(w.id) + " '" + theCommit + "on && /^    / {print substr($0, 5); exit}'",
		FromProject: "git log -1 --format=%s " + cut(w.id),
	}
}

func whoWrote(w written, log string) Question {
	want := "WANT=" + sq(w.subject) + " awk "
	return Question{
		Ask: fmt.Sprintf("Which commit has the message that begins with `%s`, and who wrote it? "+
			"Write the first seven letters of the commit and the name, as COMMIT, NAME.", w.subject),
		Kind: asFields, Form: commitName, About: aboutWords,
		FromOutput: want + `'/^commit [0-9a-f]+$/ {c = $2; m = 0} /^Author: / {a = $0; sub(/^Author: */, "", a); sub(/ *<.*/, "", a)} ` +
			`/^    / && !m {m = 1; if (substr($0, 5) == ENVIRON["WANT"]) print substr(c, 1, 7) ", " a}'`,
		FromProject: log + " --format='%H%x09%aN%x09%s' | " + want + `-F'\t' '$3 == ENVIRON["WANT"] {print substr($1, 1, 7) ", " $2}'`,
	}
}

func dayOf(w written) Question {
	return Question{
		Ask:  fmt.Sprintf("On which day was commit `%s` written? Write YYYY-MM-DD.", cut(w.id)),
		Kind: asFields, Form: oneDay, About: aboutNumber,
		FromOutput: "awk -v w=" + cut(w.id) + " '" + theCommit +
			`on && /^Date: / {printf "%s-%02d-%02d\n", $6, (index("JanFebMarAprMayJunJulAugSepOctNovDec", $3) + 2) / 3, $4; exit}'`,
		FromProject: "git log -1 --format=%as " + cut(w.id),
	}
}

func changedIn(w written, file string) Question {
	return Question{
		Ask:  fmt.Sprintf("How many changed lines does the statistic of commit `%s` give for `%s`?", cut(w.id), file),
		Kind: asLines, Form: number, About: aboutNumber,
		FromOutput:  "awk -v w=" + cut(w.id) + " -v f=" + sq(file) + " '" + theCommit + `on && $1 == f && $2 == "|" {print $3}'`,
		FromProject: "git show --format= --numstat " + cut(w.id) + " | awk -F'\\t' -v f=" + sq(file) + " '$3 == f {print $1 + $2}'",
	}
}

func askLog(log string, stat bool) asker {
	return func(o *Output) []Question {
		all, taken, times := commitsIn(o.text), map[string]bool{}, map[string]int{}
		for _, w := range all {
			times[w.subject]++
		}
		ask := func(n int, keep func(written) bool, q func(written) Question) func() (Question, bool) {
			return func() (Question, bool) {
				id := ""
				left := slices.DeleteFunc(slices.Clone(all), func(w written) bool { return taken[w.id] || !keep(w) })
				got, ok := pick(o, n, left, written.name, func(w written) Question {
					id = w.id
					return q(w)
				})
				taken[id] = true
				return got, ok
			}
		}
		fits := func(w written) bool { return readable(w.subject) && times[w.subject] == 1 }
		return three(
			ask(1, fits, subjectOf),
			ask(2, fits, func(w written) Question { return whoWrote(w, log) }),
			ask(3, func(w written) bool { return !stat || len(w.files) > 1 }, func(w written) Question {
				if stat {
					return changedIn(w, sorted(o.key+" "+w.id, w.files, itself)[0])
				}
				return dayOf(w)
			}),
		)
	}
}

func holding(word string) string {
	if word == "" {
		return ""
	}
	return " -exec grep -qF -e " + word + " {} ';'"
}

func folderOf(top, word, file string) Question {
	name := path.Base(file)
	return Question{
		Ask:  fmt.Sprintf("In which folder is the file `%s`? Give the whole path of the folder.", name),
		Kind: asSet, Form: oneName, About: aboutWords,
		FromOutput:  "awk -F/ -v n=" + sq(name) + ` '$NF == n && !/[ :]/ {sub(/\/[^\/]*$/, ""); print}'`,
		FromProject: "find " + top + " -type f -name " + sq(name) + holding(word) + ` -printf '%h\n'`,
	}
}

func namesIn(dir, word string) Question {
	return Question{
		Ask:  fmt.Sprintf("Which of the files stand directly in `%s`? Give their names without the folder, with commas between them.", dir),
		Kind: asSet, Form: names, About: aboutWords,
		FromOutput:  "awk -v d=" + sq(dir+"/") + ` 'index($0, d) == 1 {r = substr($0, length(d) + 1); if (r !~ /\//) print r}' | LC_ALL=C sort`,
		FromProject: "find " + dir + " -maxdepth 1 -type f" + holding(word) + ` -printf '%f\n' | LC_ALL=C sort`,
	}
}

func pathOf(top, word, file string) Question {
	name, parent := path.Base(file), path.Base(path.Dir(file))
	return Question{
		Ask:  fmt.Sprintf("I want to open the `%s` that stands directly in a folder named `%s`. What is its whole path?", name, parent),
		Kind: asSet, Form: oneName, About: aboutPath,
		FromOutput:  "awk -F/ -v p=" + sq(parent) + " -v n=" + sq(name) + " '$NF == n && $(NF-1) == p'",
		FromProject: "find " + top + " -type f -path " + sq("*/"+parent+"/"+name) + holding(word) + " -print",
	}
}

func askNames(top, word string) asker {
	return func(o *Output) []Question {
		files := rows(o.text)
		if slices.ContainsFunc(files, func(name string) bool { return !tidy(name) }) {
			return nil
		}
		in, taken := byFolder(files), map[string]bool{}
		few := slices.DeleteFunc(slices.Sorted(maps.Keys(in)), func(dir string) bool { return len(in[dir]) < 2 || len(in[dir]) > 6 || dir == top })
		ask := func(n int, from []string, folder func(string) string, q func(string) Question) func() (Question, bool) {
			return func() (Question, bool) {
				last := ""
				left := slices.DeleteFunc(slices.Clone(from), func(one string) bool { return taken[folder(one)] })
				got, ok := pick(o, n, left, itself, func(one string) Question {
					last = folder(one)
					return q(one)
				})
				taken[last] = true
				return got, ok
			}
		}
		taken[top] = true
		return three(
			ask(1, few, itself, func(dir string) Question { return namesIn(dir, word) }),
			ask(2, oneOfAKind(files), path.Dir, func(file string) Question { return folderOf(top, word, file) }),
			ask(3, inSeveralFolders(top, in), path.Dir, func(file string) Question { return pathOf(top, word, file) }),
		)
	}
}

func oneOfAKind(files []string) []string {
	times := map[string]int{}
	for _, file := range files {
		times[path.Base(file)]++
	}
	return slices.DeleteFunc(slices.Clone(files), func(file string) bool {
		return times[path.Base(file)] > 1 || !tidy(file) || !strings.Contains(file, "/")
	})
}

type part struct {
	command       string
	words, number func(o *Output) (Question, bool)
}

func (f *forms) joined(folders, commits []string, turn int) search {
	order := []string{}
	for n := range mixes {
		order = append(order, strconv.Itoa(n))
	}
	made := map[string][]part{}
	parts := func(mix string) []part {
		if made[mix] == nil {
			made[mix] = f.mix(folders, commits, turn, mix)
		}
		return made[mix]
	}
	between := " && "
	if turn/3%2 == 1 {
		between = dashes
	}
	return search{
		name: "joined", least: leastJoined, order: order,
		command: func(mix string) string {
			all := []string{}
			for _, one := range parts(mix) {
				if one.command == noCommand {
					return noCommand
				}
				all = append(all, one.command)
			}
			return strings.Join(all, between)
		},
		ask: func(mix string) asker { return f.keep(askParts(parts(mix))) },
	}
}

func (f *forms) mix(folders, commits []string, turn int, mix string) []part {
	one := func(what string, items []string) string {
		if len(items) == 0 {
			return ""
		}
		return sorted("mix "+mix+" "+what, items, itself)[0]
	}
	list := part{command: "git status --short", number: askStatus}
	if turn%2 == 1 {
		list = f.sizes(one("sizes", folders))
	}
	middle := f.few(one("search", folders))
	if turn/2%2 == 1 {
		middle = part{command: logOf(4, "", one("log", commits)), words: f.askSubject}
	}
	code := slices.DeleteFunc(slices.Clone(f.files), func(file string) bool { return !codeFile.MatchString(file) })
	file := f.source(one("file", code))
	if turn%3 != 0 {
		return [][]part{{list, file, middle}, {file, list, middle}}[turn%3-1]
	}
	dir := one("names", folders)
	fourth := part{command: "git ls-files " + dir, words: func(o *Output) (Question, bool) { return f.askFolder(o, dir) }}
	if turn%2 == 0 {
		middle.words = nil
	} else {
		fourth.words = nil
	}
	return []part{list, middle, file, fourth}
}

func askParts(parts []part) asker {
	return func(o *Output) []Question {
		words, numbers := []func() (Question, bool){}, []func() (Question, bool){}
		for _, one := range parts {
			if one.words != nil {
				words = append(words, func() (Question, bool) { return one.words(o) })
			}
			if one.number != nil {
				numbers = append(numbers, func() (Question, bool) { return one.number(o) })
			}
		}
		return three(append(words, numbers...)...)
	}
}

func askStatus(o *Output) (Question, bool) {
	some := slices.DeleteFunc(rows(o.text), func(line string) bool {
		return len(line) < 4 || line[1:3] != "  " || !strings.Contains("AMD", line[:1]) || !tidy(line[3:])
	})
	return pick(o, 3, some, itself, func(line string) Question {
		file := line[3:]
		return Question{
			Ask:  fmt.Sprintf("Which letter does Git show for `%s`: A, M or D?", file),
			Kind: asFields, Form: oneLetter, About: aboutNumber,
			FromOutput:  "awk -v f=" + sq(file) + ` 'substr($0, 4) == f && substr($0, 2, 2) == "  " {print substr($0, 1, 1)}'`,
			FromProject: "git diff --cached --name-status HEAD -- " + file + " | cut -c1",
		}
	})
}

func (f *forms) sizes(dir string) part {
	many := map[string][]string{}
	for _, name := range byFolder(f.files)[dir] {
		if codeFile.MatchString(name) {
			many[path.Ext(name)] = append(many[path.Ext(name)], dir+"/"+name)
		}
	}
	kinds := slices.DeleteFunc(slices.Sorted(maps.Keys(many)), func(e string) bool { return len(many[e]) < 5 || len(many[e]) > 40 })
	if len(kinds) == 0 {
		return part{command: noCommand}
	}
	ending := sorted("ending "+dir, kinds, itself)[0]
	return part{command: "wc -l " + dir + "/*" + ending, number: func(o *Output) (Question, bool) {
		return pick(o, 3, many[ending], itself, func(file string) Question {
			return Question{
				Ask:  fmt.Sprintf("How many lines does `%s` have?", file),
				Kind: asLines, Form: number, About: aboutNumber,
				FromOutput:  "awk -v f=" + sq(file) + " 'NF == 2 && $2 == f {print $1}'",
				FromProject: "awk 'END {print NR}' " + file,
			}
		})
	}}
}

func (f *forms) few(dir string) part {
	word := f.word(dir, forFew)
	if word == "" {
		return part{command: noCommand}
	}
	return part{command: "grep -rn " + word + " " + dir, words: func(o *Output) (Question, bool) {
		all, _ := hitsIn(o.text)
		single := once(o.text)
		some := slices.DeleteFunc(all, func(h hit) bool {
			return !h.later || !readable(h.text) || !single[h.text] || strings.Contains(f.seen, h.text)
		})
		return pick(o, 2, some, hit.key, textAt)
	}}
}

func (f *forms) source(file string) part {
	raw, err := os.ReadFile(file)
	all := rows(string(raw))
	if err != nil || len(all) < leastLines || len(raw) > mostSource {
		return part{command: noCommand}
	}
	command := "cat " + file
	if len(all) > 2*shown {
		from := len(all)/2 - shown/2
		command, all = fmt.Sprintf("sed -n '%d,%dp' %s", from, from+shown-1, file), all[from-1:from+shown-1]
	}
	return part{command: command, words: func(o *Output) (Question, bool) {
		single, pairs := once(o.text), [][2]string{}
		for i := range all[1:] {
			a, b := strings.TrimSpace(all[i]), strings.TrimSpace(all[i+1])
			if readable(a) && readable(b) && single[a] && single[b] && !strings.Contains(f.seen, b) {
				pairs = append(pairs, [2]string{a, b})
			}
		}
		return pick(o, 1, pairs, func(p [2]string) string { return p[0] }, func(p [2]string) Question {
			next := "WANT=" + sq(p[0]) + " awk '" + trimmed + `on {print; exit} trim($0) == ENVIRON["WANT"] {on = 1}'`
			return Question{
				Ask:  fmt.Sprintf("In `%s`, which line comes right after `%s`? Give the whole line, without the spaces in front of it.", file, p[0]),
				Kind: asSet, Form: exactly(p[1]), About: aboutWords,
				FromOutput: next, FromProject: "cat " + file + " | " + next,
			}
		})
	}}
}

func (f *forms) askSubject(o *Output) (Question, bool) {
	some := slices.DeleteFunc(commitsIn(o.text), func(w written) bool { return !readable(w.subject) || strings.Contains(f.seen, w.subject) })
	return pick(o, 2, some, written.name, subjectOf)
}

func (f *forms) askFolder(o *Output, dir string) (Question, bool) {
	some := slices.DeleteFunc(oneOfAKind(f.under(dir)), func(file string) bool { return path.Dir(file) == dir })
	return pick(o, 2, some, itself, func(file string) Question { return folderOf(dir, "", file) })
}
