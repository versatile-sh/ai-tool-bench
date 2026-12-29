package main

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
)

type commit struct{ day, subject string }

func commands(s *source, turn int) (job, error) {
	file, history, err := s.history()
	search := s.search()
	list := s.list()
	if err != nil || history == nil || search == nil || list == nil {
		return job{}, errors.Join(err, errNone)
	}
	first := fmt.Sprintf(pick(turn, "I look at the history of `%s` on the branch `%s`.", "about %s, on branch %s:", "Somebody asked me about `%s`. The real history is on the branch `%s`."), file, branch)
	return job{
		texts: []string{
			asked(first, history...),
			asked(pick(turn, "Now a search.", "next one", "Another thing."), search...),
			asked(pick(turn, "And one about the folders.", "last one", "One more, then I am done."), list...),
		},
		messages: []Message{{Name: "history", Questions: history}, {Name: "search", Questions: search}, {Name: "list", Questions: list}},
	}, nil
}

func (s *source) history() (file string, qs []Question, err error) {
	log, err := s.git("log", "--format=>%cs%x09%s", "--name-only", "--no-renames", "--no-merges", "-n", "190")
	if err != nil {
		return "", nil, err
	}
	subjects, err := s.git("log", "--format=%s")
	if err != nil {
		return "", nil, err
	}
	by, now := map[string][]commit{}, commit{}
	for line := range strings.SplitSeq(log, "\n") {
		if rest, ok := strings.CutPrefix(line, ">"); ok {
			day, subject, _ := strings.Cut(rest, "\t")
			now = commit{day, subject}
		} else if line != "" {
			by[line] = append(by[line], now)
		}
	}
	for _, file := range s.first(slices.Collect(maps.Keys(by))) {
		all := by[file]
		if s.texts[file] == "" || len(all) < 4 || len(all) > 15 {
			continue
		}
		last, older := all[0], all[2]
		if !usable(last.subject, 12, 90) || !usable(older.subject, 12, 90) || count(strings.Split(subjects, "\n"), older.subject) != 1 {
			continue
		}
		if plain, err := s.git("log", "-n", "1", "--no-merges", "--format=%s", "--", file); err != nil || strings.TrimSpace(plain) != last.subject {
			continue
		}
		return file, []Question{
			{"What is the first line of the message of the last commit that changed it? Merges do not count.", aText, last.subject},
			{"On which day was the commit `" + older.subject + "` made (committer date)? Write YYYY-MM-DD.", aText, older.day},
		}, nil
	}
	return "", nil, errNone
}

func count(lines []string, wanted string) (n int) {
	for _, line := range lines {
		if line == wanted {
			n++
		}
	}
	return n
}

func (s *source) search() []Question {
	for _, name := range s.first(slices.Collect(maps.Keys(s.words))) {
		if len(name) < 7 || strings.ToLower(name) == name || len(s.words[name]) < 4 || len(s.words[name]) > 60 {
			continue
		}
		folders := map[string][]string{}
		for _, file := range slices.Sorted(maps.Keys(s.words[name])) {
			if top, _, below := strings.Cut(file, "/"); below && strings.HasSuffix(file, ".go") {
				folders[top] = append(folders[top], file)
			}
		}
		for _, top := range slices.Sorted(maps.Keys(folders)) {
			files, lines := folders[top], s.linesWith(folders[top], name)
			if len(files) < 4 || len(files) > 10 || lines < 20 || lines > 120 {
				continue
			}
			return []Question{
				{"In which `.go` files below `" + top + "/` does the whole word `" + name + "` stand? Whole paths, with commas between them.", aSet, strings.Join(files, ", ")},
				{"On how many lines is that in all these files together?", aText, strconv.Itoa(lines)},
			}
		}
	}
	return nil
}

func (s *source) linesWith(files []string, name string) (n int) {
	for _, file := range files {
		for line := range strings.Lines(s.texts[file]) {
			if slices.Contains(word.FindAllString(line, -1), name) {
				n++
			}
		}
	}
	return n
}

func (s *source) list() []Question {
	below, inside := map[string]int{}, map[string][]string{}
	for _, file := range s.files {
		dir := path.Dir(file)
		inside[dir] = append(inside[dir], path.Base(file))
		for ; dir != "."; dir = path.Dir(dir) {
			below[dir]++
		}
	}
	for _, dir := range s.first(slices.Collect(maps.Keys(below))) {
		names := inside[dir]
		if below[dir] < 30 || below[dir] > 400 || len(names) < 2 || len(names) > 9 {
			continue
		}
		return []Question{
			{"How many files does Git track below `" + dir + "/`, at any depth?", aText, strconv.Itoa(below[dir])},
			{"Which files stand directly in `" + dir + "/`? No folders, only names, with commas between them.", aSet, strings.Join(names, ", ")},
		}
	}
	return nil
}
