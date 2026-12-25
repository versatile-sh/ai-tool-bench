package session

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	askedCall  = regexp.MustCompile(`\basked\(([^)]*)\)`)
	quotedName = regexp.MustCompile("[\"'`]([^\"'`]*)[\"'`]")
)

func requestsNamed(check string) (names []string) {
	for _, call := range askedCall.FindAllStringSubmatch(check, -1) {
		for _, name := range quotedName.FindAllStringSubmatch(call[1], -1) {
			names = append(names, name[1])
		}
	}
	return names
}

// TestACheckNamesOnlyRequestsOfItsJob finds a typing error in asked("..."), which would switch a part of a check off.
func TestACheckNamesOnlyRequestsOfItsJob(t *testing.T) {
	if got := requestsNamed(`if (asked('rough', "long")) {} ; hidden.Works(t) ; if asked("lnog") {`); !slices.Equal(got, []string{"rough", "long", "lnog"}) {
		t.Fatalf("a check that names three requests names %q", got)
	}
	named := func(task Task, name string) error {
		raw, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		ids := requestsNamed(string(raw))
		if len(ids) == 0 && strings.Contains(string(raw), `REQUEST"`) {
			t.Errorf("%s reads the variable REQUEST and asks for no request by its name", name)
		}
		for _, id := range ids {
			if !slices.ContainsFunc(task.Requests, func(one Wording) bool { return one.ID == id }) {
				t.Errorf("%s names the request %q, which its job does not have", name, id)
			}
		}
		return nil
	}
	err := filepath.WalkDir("../../sessions", func(file string, _ fs.DirEntry, err error) error {
		if err != nil || filepath.Base(file) != requestsFile {
			return err
		}
		task := Task{Dir: filepath.Dir(file)}
		if err := task.loadRequests(); err != nil {
			return err
		}
		return filepath.WalkDir(filepath.Join(task.Dir, checkFolder), func(name string, found fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil || found.IsDir() {
				return err
			}
			return named(task, name)
		})
	})
	if err != nil {
		t.Fatal(err)
	}
}
