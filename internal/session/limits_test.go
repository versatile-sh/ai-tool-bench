package session

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var limitsInside = []struct {
	find *regexp.Regexp
	ms   int
}{
	{regexp.MustCompile(`\btimeout: ?([\d_]+)`), 1},
	{regexp.MustCompile(`--test-timeout[= ]([\d_]+)`), 1},
	{regexp.MustCompile(`\bsetTimeout\(.*, ?([\d_]+)\)`), 1},
	{regexp.MustCompile(`\btimeout (?:-\S+ \S+ )*([\d_]+)\b`), 1000},
	{regexp.MustCompile(`(?:After|WithTimeout|WithDeadline|AfterFunc|NewTimer)\(.*?\b([\d_]+) ?\* ?time\.Second`), 1000},
}

func tooShort(text string) []string {
	const pause, least = 1000, 60_000
	found := []string{}
	for line := range strings.Lines(text) {
		for _, limit := range limitsInside {
			for _, match := range limit.find.FindAllStringSubmatch(line, -1) {
				if n, err := strconv.Atoi(strings.ReplaceAll(match[1], "_", "")); err == nil && n*limit.ms >= pause && n*limit.ms < least {
					found = append(found, strings.TrimSpace(match[0]))
				}
			}
		}
	}
	return found
}

func TestNoHiddenCheckGivesUpInLessThanAMinute(t *testing.T) {
	for text, want := range map[string]int{
		"spawnSync(node, args, { timeout: 25_000 })": 1, "setTimeout(() => done('it never ends'), 5000)": 1, "exec timeout -k 2 40 ./a.test": 1, "node --test --test-timeout 20000 a.js": 1, "case <-time.After(5 * time.Second):": 1,
		"context.WithTimeout(t.Context(), 10*time.Second)": 1, "spawnSync(node, args, { timeout: 60_000 })": 0, "setTimeout(() => client.destroy(), 200)": 0, "time.Sleep(2 * time.Second)": 0,
	} {
		if got := tooShort(text); len(got) != want {
			t.Errorf("%s gives %q", text, got)
		}
	}
	err := filepath.WalkDir("../../sessions", func(path string, entry fs.DirEntry, err error) error {
		parts := strings.Split(filepath.ToSlash(path), "/")
		if err != nil || entry.IsDir() || !strings.Contains("/"+strings.Join(parts[:len(parts)-1], "/")+"/", "/check/") && !strings.Contains(path, "/lib/") {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, limit := range tooShort(string(raw)) {
			t.Errorf("%s: %q can turn a right answer into a wrong one on a slow computer; use a minute or more, or no limit", path, limit)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
