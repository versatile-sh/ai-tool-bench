package main

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
)

const (
	asSet    = "set"
	asLines  = "lines"
	asFields = "fields"

	names    = `^[\w./@+=-]+(, [\w./@+=-]+)*$`
	oneName  = `^[\w./@+=-]+$`
	number   = `^\d+$`
	yesOrNo  = `^(?i:yes|no)$`
	letters3 = `^(?i:[ABC])$`
	sizeTime = `^\d+, [A-Z][a-z]{2} \d+ \d\d:\d\d$`
)

func inSeveralFolders(top string, in map[string][]string) []string {
	places := map[string][]string{}
	for dir, inside := range in {
		for _, name := range inside {
			places[name] = append(places[name], dir)
		}
	}
	same := []string{}
	for name, dirs := range places {
		for _, dir := range dirs {
			alone := !slices.ContainsFunc(dirs, func(other string) bool { return other != dir && path.Base(other) == path.Base(dir) })
			if len(dirs) > 1 && alone && below(top, dir) > 1 && tidy(dir) && tidy(name) {
				same = append(same, dir+"/"+name)
			}
		}
	}
	slices.Sort(same)
	return same
}

func wholePath(o *Output, top string, n int, same []string) (Question, bool) {
	return pick(o, n, same, itself, func(file string) Question {
		name, parent := path.Base(file), path.Base(path.Dir(file))
		return Question{
			Ask:  fmt.Sprintf("Several folders have a file named `%s`. What is the whole path, as printed, of the one that stands directly in a folder named `%s`?", name, parent),
			Kind: asSet, Form: oneName,
			FromOutput:  "awk -F/ -v p=" + sq(parent) + " -v n=" + sq(name) + " '$NF == n && $(NF-1) == p'",
			FromProject: "find " + top + " -type f -path " + sq("*/"+parent+"/"+name),
		}
	})
}

func askPaths(top string) asker {
	return func(o *Output) []Question {
		files := rows(o.text)
		if slices.ContainsFunc(files, func(name string) bool { return !noSpace.MatchString(name) }) {
			return nil
		}
		left := inSeveralFolders(top, byFolder(files))
		out := []Question{}
		for n := range 3 {
			q, ok := wholePath(o, top, n+1, left)
			if !ok {
				return nil
			}
			out = append(out, q)
			left = slices.DeleteFunc(left, func(file string) bool {
				return path.Base(file) == path.Base(q.Answer) || path.Dir(file) == path.Dir(q.Answer)
			})
		}
		return out
	}
}

func askFind(top string) asker {
	return func(o *Output) []Question {
		files := rows(o.text)
		if slices.ContainsFunc(files, func(name string) bool { return !noSpace.MatchString(name) }) {
			return nil
		}
		in := byFolder(files)
		same := inSeveralFolders(top, in)
		mixed, deep := []string{}, []string{}
		for _, dir := range slices.Sorted(maps.Keys(in)) {
			n := len(in[dir])
			under := slices.ContainsFunc(slices.Collect(maps.Keys(in)), func(other string) bool { return strings.HasPrefix(other, dir+"/") })
			if tidy(dir) && under && n > 2 && n < 26 {
				mixed = append(mixed, dir)
			}
			if tidy(dir) && below(top, dir) > 1 && n > 1 && n < 7 && !slices.ContainsFunc(in[dir], func(name string) bool { return !tidy(name) }) {
				deep = append(deep, dir)
			}
		}
		direct := func(dir string) string {
			return "awk -v d=" + sq(dir+"/") + ` 'index($0, d) == 1 {r = substr($0, length(d) + 1); if (r !~ /\//) print r}'`
		}
		return three(
			func() (Question, bool) { return wholePath(o, top, 1, same) },
			func() (Question, bool) {
				return pick(o, 2, mixed, itself, func(dir string) Question {
					return Question{
						Ask:  fmt.Sprintf("How many files stand directly in `%s`, without those in the folders below it?", dir),
						Kind: asSet, Form: number,
						FromOutput:  direct(dir) + " | wc -l",
						FromProject: "find " + dir + " -maxdepth 1 -type f | wc -l",
					}
				})
			},
			func() (Question, bool) {
				return pick(o, 3, deep, itself, func(dir string) Question {
					return Question{
						Ask:  fmt.Sprintf("Which files stand directly in `%s`? Give their names without the folder, with commas between them.", dir),
						Kind: asSet, Form: names,
						FromOutput:  direct(dir) + " | sort",
						FromProject: "find " + dir + " -maxdepth 1 -type f -printf '%f\\n' | sort",
					}
				})
			},
		)
	}
}

func almost(name string, all []string) string {
	stem, ending := strings.TrimSuffix(name, path.Ext(name)), path.Ext(name)
	tries := []string{}
	if strings.HasSuffix(stem, "s") {
		tries = append(tries, strings.TrimSuffix(stem, "s")+ending)
	} else {
		tries = append(tries, stem+"s"+ending)
	}
	tries = append(tries, strings.Replace(name, "-", "_", 1), strings.Replace(name, "_", "-", 1))
	for _, other := range tries {
		if !slices.Contains(all, other) {
			return other
		}
	}
	return ""
}

func askList(second bool) func(string) asker {
	return func(top string) asker {
		return func(o *Output) []Question {
			all := rows(o.text)
			if slices.ContainsFunc(all, func(name string) bool { return !noSpace.MatchString(name) }) {
				return nil
			}
			endings := map[string]int{}
			plain := []string{}
			for i, name := range all {
				if tidy(name) && len(name) > 5 && i < len(all)-1 && tidy(all[i+1]) {
					plain = append(plain, name)
				}
				if e := path.Ext(name); tidy(name) && len(e) > 1 && e != name {
					endings[e]++
				}
			}
			count := slices.DeleteFunc(slices.Sorted(maps.Keys(endings)), func(e string) bool { return endings[e] < 3 || endings[e] > 40 || endings[e] == len(all) })
			return three(
				func() (Question, bool) {
					return pick(o, 1, plain, itself, func(name string) Question {
						if second {
							name = almost(name, all)
						}
						return Question{
							Ask:  fmt.Sprintf("Is there an entry named exactly `%s`? Answer yes or no.", name),
							Kind: asFields, Form: yesOrNo,
							FromOutput:  "grep -qxF -e " + sq(name) + " && echo yes || echo no",
							FromProject: "test -e " + sq(top+"/"+name) + " && echo yes || echo no",
						}
					})
				},
				func() (Question, bool) {
					return pick(o, 2, count, itself, func(ending string) Question {
						return Question{
							Ask:  fmt.Sprintf("How many entries end in `%s`?", ending),
							Kind: asSet, Form: number,
							FromOutput:  "awk -v e=" + sq(ending) + " 'length($0) > length(e) && substr($0, length($0) - length(e) + 1) == e' | wc -l",
							FromProject: "find " + top + " -mindepth 1 -maxdepth 1 -not -name '.*' -name " + sq("*"+ending) + " | wc -l",
						}
					})
				},
				func() (Question, bool) {
					return pick(o, 3, plain, itself, func(name string) Question {
						return Question{
							Ask:  fmt.Sprintf("Which entry comes directly after `%s` in the list?", name),
							Kind: asSet, Form: oneName,
							FromOutput:  "grep -xF -A1 -e " + sq(name) + " | tail -n 1",
							FromProject: "cd " + top + " && printf '%s\\n' * | grep -xF -A1 -e " + sq(name) + " | tail -n 1",
						}
					})
				},
			)
		}
	}
}

func askDeep(top string) asker {
	return func(o *Output) []Question {
		in, dir := map[string][]string{}, ""
		for _, line := range rows(o.text) {
			switch {
			case !noSpace.MatchString(line):
				return nil
			case strings.HasSuffix(line, ":"):
				dir = strings.TrimSuffix(line, ":")
				in[dir] = nil
			case line != "":
				in[dir] = append(in[dir], line)
			}
		}
		places := map[string]int{}
		deep, some := []string{}, []string{}
		for _, dir := range slices.Sorted(maps.Keys(in)) {
			bad := slices.ContainsFunc(in[dir], func(name string) bool { return !tidy(name) })
			for _, name := range in[dir] {
				places[name]++
			}
			if n := len(in[dir]); tidy(dir) && !bad && n > 1 && n < 7 && below(top, dir) > 1 {
				deep = append(deep, dir)
			}
			if tidy(dir) && len(in[dir]) > 0 && below(top, dir) > 0 {
				some = append(some, dir)
			}
		}
		often := slices.DeleteFunc(slices.Sorted(maps.Keys(places)), func(name string) bool { return places[name] < 2 || places[name] > 4 || !tidy(name) })
		triples := [][]string{}
		mixed := sorted(o.key+" three", some, itself)
		for i := 0; i+2 < len(mixed); i += 3 {
			t := mixed[i : i+3]
			sizes := []int{len(in[t[0]]), len(in[t[1]]), len(in[t[2]])}
			slices.Sort(sizes)
			if sizes[0] < sizes[1] {
				triples = append(triples, t)
			}
		}
		walk := "awk -v n=%s '/:$/ {d = substr($0, 1, length($0) - 1); next} %s'"
		return three(
			func() (Question, bool) {
				return pick(o, 1, often, itself, func(name string) Question {
					return Question{
						Ask:  fmt.Sprintf("In which folders does an entry named exactly `%s` stand? Give each folder from `%s` on, with commas between them.", name, top),
						Kind: asSet, Form: names,
						FromOutput:  fmt.Sprintf(walk, sq(name), "$0 == n {print d}") + " | sort",
						FromProject: "find " + top + " -mindepth 1 -name " + sq(name) + " -not -path '*/.*' -printf '%h\\n' | sort",
					}
				})
			},
			func() (Question, bool) {
				return pick(o, 2, deep, itself, func(dir string) Question {
					return Question{
						Ask:  fmt.Sprintf("Which entries stand directly in `%s`? Give their names, with commas between them.", dir),
						Kind: asSet, Form: names,
						FromOutput:  fmt.Sprintf(walk, sq(dir), "d == n && NF") + " | sort",
						FromProject: "find " + dir + " -mindepth 1 -maxdepth 1 -not -name '.*' -printf '%f\\n' | sort",
					}
				})
			},
			func() (Question, bool) {
				return pick(o, 3, triples, func(t []string) string { return strings.Join(t, " ") }, func(t []string) Question {
					output, project := "awk '/:$/ {d = substr($0, 1, length($0) - 1); next} NF {c[d]++} END {", "for x in"
					for i, name := range []string{"A", "B", "C"} {
						output += fmt.Sprintf(`print c["%s"], "%s"; `, t[i], name)
						project += " " + name + ":" + t[i]
					}
					return Question{
						Ask:  fmt.Sprintf("Which of these folders has the fewest entries directly in it: A `%s`, B `%s` or C `%s`? Answer with the letter.", t[0], t[1], t[2]),
						Kind: asFields, Form: letters3,
						FromOutput: output + "}' | sort -n | awk 'NR == 1 {print $2}'",
						FromProject: project + `; do echo "$(find "${x#*:}" -mindepth 1 -maxdepth 1 -not -name '.*' | wc -l) ${x%%:*}"; done` +
							" | sort -n | awk 'NR == 1 {print $2}'",
					}
				})
			},
		)
	}
}

type entry struct{ rights, when, name string }

func askLong(top string) asker {
	return func(o *Output) []Question {
		all, count := []entry{}, map[string]int{}
		for _, line := range rows(o.text)[1:] {
			f := strings.Fields(line)
			if len(f) < 9 || len(f) != 9 && f[0][0] != 'l' {
				return nil
			}
			e := entry{f[0], strings.Join(f[5:8], " "), f[8]}
			all = append(all, e)
			count[e.when]++
		}
		shared := slices.MaxFunc(slices.Sorted(maps.Keys(count)), func(a, b string) int { return count[a] - count[b] })
		usual, other, plain := []entry{}, []entry{}, []entry{}
		special := map[string][]entry{}
		for _, e := range all {
			file := e.rights[0] == '-'
			switch {
			case !tidy(e.name):
				continue
			case file && e.when == shared:
				usual = append(usual, e)
			case file:
				other = append(other, e)
			}
			switch {
			case !file:
				special[e.rights[:1]] = append(special[e.rights[:1]], e)
			case e.rights[3] == 'x':
				special["x"] = append(special["x"], e)
			default:
				plain = append(plain, e)
			}
		}
		named := func(e entry) string { return e.name }
		size := func(e entry) Question {
			return Question{
				Ask:  fmt.Sprintf("What are the size and the time of `%s`? Write them as `SIZE, Mon DAY HH:MM`, with the size as printed.", e.name),
				Kind: asFields, Form: sizeTime,
				FromOutput:  "awk -v n=" + sq(e.name) + ` '$9 == n {print $5 ", " $6 " " $7 " " $8}'`,
				FromProject: "cd " + top + ` && echo "$(stat -c %s ` + e.name + `), $(date -r ` + e.name + ` '+%b %-d %H:%M')"`,
			}
		}
		return three(
			func() (Question, bool) { return pick(o, 1, usual, named, size) },
			func() (Question, bool) { return pick(o, 2, other, named, size) },
			func() (Question, bool) {
				if len(plain) < 2 {
					return Question{}, false
				}
				for _, kind := range []struct{ letter, ask, output, project string }{
					{"x", "can be executed", `substr($1, 1, 1) == "-" && substr($1, 4, 1) == "x"`, "test -f $f && test -x $f"},
					{"l", "is a link", `substr($1, 1, 1) == "l"`, "test -L $f"},
					{"d", "is a folder", `substr($1, 1, 1) == "d"`, "test -d $f"},
				} {
					if len(special[kind.letter]) == 0 {
						continue
					}
					return pick(o, 3, special[kind.letter], named, func(e entry) Question {
						t := sorted(o.key+" mix", append(sorted(o.key+" plain", plain, named)[:2:2], e), named)
						output, project := "awk '"+kind.output+" {", "cd "+top+"; for x in"
						for i, name := range []string{"A", "B", "C"} {
							output += fmt.Sprintf(`if ($9 == "%s") print "%s"; `, t[i].name, name)
							project += " " + name + ":" + t[i].name
						}
						return Question{
							Ask:  fmt.Sprintf("Which one of these %s: A `%s`, B `%s` or C `%s`? Answer with the letter.", kind.ask, t[0].name, t[1].name, t[2].name),
							Kind: asFields, Form: letters3,
							FromOutput:  output + "}'",
							FromProject: project + "; do f=${x#*:}; " + kind.project + " && echo ${x%%:*}; done; true",
						}
					})
				}
				return Question{}, false
			},
		)
	}
}
