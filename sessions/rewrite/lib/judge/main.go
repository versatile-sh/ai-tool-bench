// Command judge compares a finished folder with the places that had to change, and says which are right, missed or unclear.
// In code it does not judge layout, comments and the import lines of Go; every other change in a file of any kind counts.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

func main() {
	list := flag.String("places", "", "file with one place in each line")
	before := flag.String("before", "", "folder with the code before the work")
	after := flag.String("after", "", "folder with the code after the work")
	apply := flag.Bool("apply", false, "write the right result into the folder after instead of judging it")
	flag.Parse()
	places, err := read(*list)
	if err == nil && *apply {
		err = write(places, *before, *after)
	} else if err == nil {
		err = report(os.Stdout, places, *before, *after)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func read(path string) (map[string][]Place, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := map[string][]Place{}
	lines := bufio.NewScanner(bytes.NewReader(raw))
	lines.Buffer(nil, 1<<22)
	for lines.Scan() {
		var p Place
		if err := json.Unmarshal(lines.Bytes(), &p); err != nil {
			return nil, err
		}
		out[p.File] = append(out[p.File], p)
	}
	return out, lines.Err()
}

func write(places map[string][]Place, before, after string) error {
	for name, list := range places {
		raw, err := os.ReadFile(filepath.Join(before, name))
		if err != nil {
			return err
		}
		text, err := rewritten(string(raw), list)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if err := os.WriteFile(filepath.Join(after, name), []byte(text), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func report(out io.Writer, places map[string][]Place, before, after string) error {
	old, err := files(before)
	if err != nil {
		return err
	}
	now, err := files(after)
	if err != nil {
		return err
	}
	fresh, err := kept(after, slices.DeleteFunc(now, func(name string) bool { return slices.Contains(old, name) }))
	if err != nil {
		return err
	}
	var all Verdict
	again, added, total := 0, 0, 0
	for _, name := range old {
		v, err := judged(name, before, after, places[name])
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if all.add(v); v.Printed > mostPrinted {
			again++
			all.note("printed again: %s has %d lines with the same words in another layout", name, v.Printed)
		}
		for _, p := range places[name] {
			if !p.Free {
				total++
			}
		}
	}
	for _, name := range fresh {
		raw, err := os.ReadFile(filepath.Join(after, name))
		if err != nil {
			return err
		}
		added++
		lines := strings.Split(text(raw), "\n")
		all.Read = append(all.Read, spot{now: span{0, len(lines)}}.drawn(name+" (a new file)", nil, lines, 0))
	}
	for _, line := range all.Notes[:min(len(all.Notes), 12)] {
		fmt.Fprintln(out, "    "+line)
	}
	say(out, all.Read)
	verdict(out, "every place", total == 0 || all.Missed > 0, all.Unclear > 0)
	verdict(out, "nothing else", again > 0, all.Elsewhere+added > 0)
	fmt.Fprintf(out, "COUNT right %d %d\nCOUNT missed %d %d\nCOUNT unclear %d %d\n", all.Right, total, all.Missed, total, all.Unclear, all.Unclear)
	fmt.Fprintf(out, "COUNT elsewhere %d %d\nCOUNT comments %d %d\n", all.Elsewhere, all.Elsewhere, all.Comments, all.Comments)
	fmt.Fprintf(out, "COUNT files %d %d\nCOUNT reprinted %d %d\n", added, added, again, again)
	return nil
}

const (
	mostPrinted = 30
	mostRead    = 100_000
)

func judged(name, before, after string, places []Place) (Verdict, error) {
	raw, err := os.ReadFile(filepath.Join(before, name))
	if err != nil {
		return Verdict{}, err
	}
	if done, err := os.ReadFile(filepath.Join(after, name)); err == nil {
		if len(places) == 0 && bytes.Equal(raw, done) {
			return Verdict{}, nil
		}
		return Judge(name, text(raw), text(done), places)
	}
	gone := Verdict{Elsewhere: 1, Read: []string{fmt.Sprintf("%s\n- the whole file is gone; it had %d lines", name, strings.Count(string(raw), "\n"))}}
	for _, p := range places {
		if !p.Free {
			gone.Unclear++
		}
	}
	return gone, nil
}

func verdict(out io.Writer, name string, failed, unclear bool) {
	word := "PASS "
	switch {
	case failed:
		word = "FAIL "
	case unclear:
		word = "UNCLEAR "
	}
	fmt.Fprintln(out, word+name)
}

func say(out io.Writer, pieces []string) {
	size := 0
	for i, piece := range pieces {
		if size += len(piece); size > mostRead {
			fmt.Fprintf(out, "READ (%d more pieces are not shown)\n", len(pieces)-i)
			return
		}
		fmt.Fprintln(out, "READ "+strings.ReplaceAll(piece, "\n", "\nREAD ")+"\nREAD ")
	}
}

func text(raw []byte) string {
	if !bytes.ContainsRune(raw, 0) {
		return string(raw)
	}
	return fmt.Sprintf("%d bytes that are no text, with the checksum %08x", len(raw), crc32.ChecksumIEEE(raw))
}

func kept(root string, names []string) ([]string, error) {
	const none = 1
	git := exec.CommandContext(context.Background(), "git", "-c", "safe.directory=*", "-C", root, "check-ignore", "-z", "--stdin")
	git.Stdin = strings.NewReader(strings.Join(names, "\x00"))
	said, err := git.Output()
	var ended *exec.ExitError
	if err != nil && (!errors.As(err, &ended) || ended.ExitCode() != none) {
		return nil, fmt.Errorf("git does not say which files it ignores: %w", err)
	}
	ignored := strings.Split(string(said), "\x00")
	return slices.DeleteFunc(names, func(name string) bool { return slices.Contains(ignored, name) }), nil
}

func files(root string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if slices.Contains([]string{".git", "node_modules", "dist", "hiddencheck"}, entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type().IsRegular() {
			out = append(out, strings.TrimPrefix(path, root+"/"))
		}
		return nil
	})
	return out, err
}
