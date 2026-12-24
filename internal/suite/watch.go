package suite

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"
)

type event struct {
	Time                          time.Time
	Action, Package, Test, Output string
	Elapsed                       float64
}

type watch struct {
	out     io.Writer
	short   map[string]string
	entry   map[key]bool
	last    time.Time
	running map[key]bool
	spent   map[key]float64
	said    map[key]string
	order   []key
}

func (w *watch) read(from io.Reader) error {
	for lines := bufio.NewReader(from); ; {
		line, err := lines.ReadString('\n')
		var e event
		if json.Unmarshal([]byte(line), &e) == nil {
			w.see(e)
		} else {
			fmt.Fprint(w.out, line)
		}
		if errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return err
		}
	}
}

func (w *watch) see(e event) {
	at := key{w.short[e.Package], e.Test}
	switch {
	case e.Action == "build-output":
		fmt.Fprint(w.out, e.Output)
	case e.Action == "output":
		if _, begun := w.said[at]; !begun {
			w.order = append(w.order, at)
		}
		if !strings.HasPrefix(e.Output, "=== ") {
			w.said[at] += e.Output
		}
	case e.Test != "":
		w.share(at, e)
	case e.Action == "pass" || e.Action == "fail":
		w.close(at.pkg, e)
	}
	if e.Test != "" && e.Action == "skip" {
		fmt.Fprintf(w.out, "skip %s %s\n%s", at.pkg, at.name, w.said[at])
	}
	if e.Test != "" && (e.Action == "pass" || e.Action == "skip") {
		w.said[at] = ""
	}
}

func above(at key) []key {
	var all []key
	for i, c := range at.name {
		if c == '/' {
			all = append(all, key{at.pkg, at.name[:i]})
		}
	}
	return all
}

func (w *watch) owner(at key) key {
	for _, one := range slices.Backward(append(above(at), at)) {
		if w.entry[one] {
			return one
		}
	}
	return at
}

func (w *watch) share(at key, e event) {
	working := maps.Clone(w.running)
	for one := range w.running {
		for _, parent := range above(one) {
			delete(working, parent)
		}
	}
	for one := range working {
		w.spent[w.owner(one)] += e.Time.Sub(w.last).Seconds() / float64(len(working))
	}
	w.last = e.Time
	switch e.Action {
	case "run", "cont":
		w.running[at] = true
		w.spent[w.owner(at)] += 0
		return
	}
	delete(w.running, at)
	if e.Action != "pause" && !strings.Contains(at.name, "/") {
		for _, one := range slices.SortedFunc(maps.Keys(w.spent), func(a, b key) int { return strings.Compare(a.name, b.name) }) {
			if one == at || one.pkg == at.pkg && strings.HasPrefix(one.name, at.name+"/") {
				fmt.Fprintf(w.out, "time %s %s %.1f\n", one.pkg, one.name, w.spent[one])
			}
		}
	}
}

func (w *watch) close(pkg string, e event) {
	verdict := "ok  "
	if e.Action == "fail" {
		verdict = "FAIL"
	}
	var rest []key
	for _, at := range w.order {
		switch {
		case at.pkg != pkg:
			rest = append(rest, at)
			continue
		case e.Action == "fail":
			fmt.Fprint(w.out, w.said[at])
		}
		delete(w.said, at)
		delete(w.running, at)
	}
	w.order = rest
	fmt.Fprintf(w.out, "%s %s %.1fs\n", verdict, pkg, e.Elapsed)
}

func (w *watch) missed(tests []Test) bool {
	missed := false
	for _, t := range tests {
		if _, ran := w.spent[key{t.Package, t.Name}]; ran {
			continue
		}
		if strings.Contains(t.Name, "/") {
			fmt.Fprintf(w.out, "gone %s %s: take its line out of %s\n", t.Package, t.Name, File)
			continue
		}
		fmt.Fprintf(w.out, "MISSED %s %s was chosen and did not run\n", t.Package, t.Name)
		missed = true
	}
	return missed
}
