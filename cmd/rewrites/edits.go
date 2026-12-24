package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type place struct {
	File string
	At   int
	Old  string
	New  []string
	Free bool
}

type edit struct {
	File string `json:"file_path"`
	Old  string `json:"old_string"`
	New  string `json:"new_string"`
	All  bool   `json:"replace_all,omitempty"`
}

type byHand struct {
	places int
	text   string
}

func read(list string) (files map[string][]place, order []string, err error) {
	raw, err := os.ReadFile(list)
	if err != nil {
		return nil, nil, err
	}
	files = map[string][]place{}
	for line := range bytes.Lines(raw) {
		var p place
		if err := json.Unmarshal(line, &p); err != nil {
			return nil, nil, err
		}
		if files[p.File] == nil {
			order = append(order, p.File)
		}
		files[p.File] = append(files[p.File], p)
	}
	return files, order, nil
}

func edits(check, source string) (byHand, error) {
	files, order, err := read(filepath.Join(check, "places.jsonl"))
	if err != nil {
		return byHand{}, err
	}
	imports, _, err := read(filepath.Join(check, "imports.jsonl"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return byHand{}, err
	}
	var text strings.Builder
	calls, out := json.NewEncoder(&text), byHand{}
	calls.SetEscapeHTML(false)
	for _, name := range order {
		code, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			return byHand{}, err
		}
		must := slices.DeleteFunc(files[name], func(p place) bool { return p.Free })
		out.places += len(must)
		list, err := ofFile("/work/repo/"+name, string(code), slices.Concat(imports[name], must))
		if err != nil {
			return byHand{}, err
		}
		for _, e := range list {
			if err := calls.Encode(e); err != nil {
				return byHand{}, err
			}
		}
	}
	out.text = text.String()
	return out, nil
}

func ofFile(name, code string, places []place) ([]edit, error) {
	slices.SortFunc(places, func(a, b place) int { return a.At - b.At })
	out, now := []edit{}, code
	for i := 0; i < len(places); {
		from := lineStart(code, places[i].At)
		to := from
		for ; i < len(places) && (to == from || places[i].At < to); i++ {
			to = lineEnd(code, places[i].At+len(places[i].Old))
		}
		for start := from; ; start = lineStart(code, start-1) {
			lead := rightText(code, places, start, from)
			one := edit{File: name, Old: strings.TrimSpace(lead + code[from:to]), New: strings.TrimSpace(lead + rightText(code, places, from, to))}
			stands := strings.Count(now, one.Old)
			one.All = stands > 1
			if one.All && start > 0 && !sameEverywhere(code, places, one) {
				continue
			}
			if stands > 0 {
				now = strings.ReplaceAll(now, one.Old, one.New)
				out = append(out, one)
			}
			break
		}
	}
	if now != rightText(code, places, 0, len(code)) {
		return nil, fmt.Errorf("single edits cannot give the right result of %s", name)
	}
	return out, nil
}

func lineStart(code string, at int) int { return strings.LastIndexByte(code[:at], '\n') + 1 }

func lineEnd(code string, at int) int {
	if end := strings.IndexByte(code[at:], '\n'); end >= 0 {
		return at + end
	}
	return len(code)
}

func rightText(code string, places []place, from, to int) string {
	var out strings.Builder
	for _, p := range places {
		if p.At >= from && p.At+len(p.Old) <= to {
			out.WriteString(code[from:p.At] + p.New[len(p.New)-1])
			from = p.At + len(p.Old)
		}
	}
	return out.String() + code[from:to]
}

func sameEverywhere(code string, places []place, one edit) bool {
	for at := strings.Index(code, one.Old); at >= 0; {
		end := at + len(one.Old)
		if rightText(code, places, at, end) != one.New {
			return false
		}
		next := strings.Index(code[end:], one.Old)
		if next < 0 {
			break
		}
		at = end + next
	}
	return true
}
