// Command overall-maker picks the projects of sessions/overall or sessions/overall-usual-start and writes the jobs. It needs git and the network, and it runs nothing of a project.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	pilots  = 1
	depth   = 201
	fewest  = 100
	leastKB = 3_000
	mostKB  = 100_000
)

// wanted is how many projects each test has, without the one of its pilot.
var wanted = map[string]int{"overall": 24, "overall-usual-start": 24}

var (
	notAName  = regexp.MustCompile(`[^a-z0-9]+`)
	permitted = []string{"mit", "apache-2.0", "bsd-2-clause", "bsd-3-clause", "isc"}
	errNone   = errors.New("nothing fits")
)

// Project is one chosen repository; Use is "test" or "pilot".
type Project struct {
	Name   string `json:"name"`
	Input  string `json:"input"`
	Commit string `json:"commit"`
	Use    string `json:"use"`
}

type listed struct {
	Name    string `json:"name"`
	Licence string `json:"licence"`
	KB      int    `json:"kb"`
}

type maker struct {
	dir    string
	tests  int
	list   []listed
	pinned map[string]string
	barred []string
	handed []Handed
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := choose(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func choose(ctx context.Context, args []string, out io.Writer) error {
	name := strings.Join(append(args, "overall")[:max(1, len(args))], " ")
	if wanted[name] == 0 {
		return fmt.Errorf("no test has the name %q", name)
	}
	root, err := repo.Root()
	if err != nil {
		return err
	}
	m, err := known(filepath.Join(root, "sessions", name))
	if err != nil {
		return err
	}
	m.tests = wanted[name]
	chosen, taken, skipped, err := m.projects(ctx, out)
	if err != nil {
		return err
	}
	handed := []Handed{}
	for _, h := range m.handed {
		taken[letters(path.Base(h.Name))] = true
	}
	for _, kind := range forms {
		of, err := m.hand(ctx, kind, len(chosen), taken)
		if err != nil {
			return err
		}
		handed = append(handed, of...)
		for turn, p := range chosen {
			made, err := of[turn].job(ctx, kind, turn)
			if err != nil {
				return err
			}
			if err := made.write(m.dir, p); err != nil {
				return err
			}
			fmt.Fprintln(out, kind.name, turn+1, of[turn].URL)
		}
	}
	text, err := result.JSON(chosen)
	texts, wrong := result.JSON(handed)
	return errors.Join(err, wrong, os.WriteFile(filepath.Join(m.dir, "chosen.json"), text, 0o600), os.WriteFile(filepath.Join(m.dir, "handed.json"), texts, 0o600),
		os.WriteFile(filepath.Join(m.dir, "skipped.tsv"), []byte(skipped), 0o600))
}

func (m *maker) projects(ctx context.Context, out io.Writer) (chosen []Project, taken map[string]bool, skipped string, err error) {
	taken, skipped = map[string]bool{}, "project\treason\n"
	for _, one := range m.list {
		if len(chosen) == m.tests+pilots {
			break
		}
		if taken[letters(path.Base(one.Name))] {
			skipped += one.Name + "\thas the name of another one\n"
			continue
		}
		p, jobs, err := m.try(ctx, one, len(chosen))
		if ctx.Err() != nil {
			return nil, nil, "", ctx.Err()
		}
		if err != nil {
			skipped += one.Name + "\t" + strings.ReplaceAll(err.Error(), "\n", " ") + "\n"
			continue
		}
		p.Use = "test"
		if len(chosen) >= m.tests {
			p.Use = "pilot"
		}
		for _, job := range jobs {
			if err := job.write(m.dir, p); err != nil {
				return nil, nil, "", err
			}
		}
		chosen, taken[letters(path.Base(one.Name))] = append(chosen, p), true
		fmt.Fprintf(out, "%d %s\n", len(chosen), one.Name)
	}
	return chosen, taken, skipped, nil
}

func known(dir string) (*maker, error) {
	m := &maker{dir: dir, pinned: map[string]string{}}
	raw, err := os.ReadFile(filepath.Join(dir, "..", "overall", "search.json"))
	if err := errors.Join(err, json.Unmarshal(raw, &m.list)); err != nil {
		return nil, err
	}
	used, err := os.ReadFile(filepath.Join(dir, "used.txt"))
	if err != nil {
		return nil, err
	}
	for name := range strings.Lines(string(used)) {
		m.barred = append(m.barred, letters(name))
	}
	raw, err = os.ReadFile(filepath.Join(dir, "chosen.json"))
	if errors.Is(err, os.ErrNotExist) {
		return m, nil
	}
	var chosen []Project
	err = errors.Join(err, json.Unmarshal(raw, &chosen))
	for _, p := range chosen {
		m.pinned[p.Name] = p.Commit
	}
	raw, missing := os.ReadFile(filepath.Join(dir, "handed.json"))
	return m, errors.Join(err, missing, json.Unmarshal(raw, &m.handed))
}

func letters(name string) string { return notAName.ReplaceAllString(strings.ToLower(name), "") }

func (m *maker) try(ctx context.Context, one listed, turn int) (p Project, jobs []job, err error) {
	_, short, _ := strings.Cut(one.Name, "/")
	switch {
	case slices.Contains(m.barred, letters(short)):
		return p, nil, errors.New("used before")
	case !slices.Contains(permitted, one.Licence):
		return p, nil, errors.New("licence " + one.Licence)
	case one.KB < leastKB || one.KB > mostKB:
		return p, nil, fmt.Errorf("%d KB", one.KB)
	}
	url, commit := "https://github.com/"+one.Name, m.pinned[one.Name]
	if commit == "" {
		if commit, err = headOf(ctx, one.Name); err != nil {
			return p, nil, err
		}
		if err := look(ctx, one.Name, commit); err != nil {
			return p, nil, err
		}
	}
	if err := harmless(ctx, one.Name); err != nil {
		return p, nil, err
	}
	p = Project{Name: one.Name, Input: strings.Trim(notAName.ReplaceAllString(strings.ToLower(short), "_"), "_"), Commit: commit}
	source, err := inputs.Fetch(ctx, p.Input, result.Input{Kind: "git", URL: url, Commit: commit, Depth: depth})
	if err != nil {
		return p, nil, err
	}
	at, err := open(ctx, source, one.Name)
	if err != nil {
		return p, nil, err
	}
	for _, kind := range kinds {
		made, err := kind.make(at, turn)
		if err != nil {
			return p, nil, fmt.Errorf("no job of the kind %s: %w", kind.name, err)
		}
		made.kind = kind.name
		jobs = append(jobs, made)
	}
	return p, jobs, nil
}
