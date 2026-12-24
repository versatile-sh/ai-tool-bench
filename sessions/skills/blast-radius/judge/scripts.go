package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/judge"
)

const (
	secondsForAll          = 400 * time.Second
	threeTimesThe30Seconds = "90"
)

const keepWhatIsThere = `set -e
for dir in "$GOCACHE" "$GOTMPDIR"; do [ -z "$dir" ] || mkdir -p "$dir"; done
cp -a . "$KEPT/found"
`

const undoAgentEdits = `set -e
found=
for commit in $(git rev-list --all --reflog --reverse HEAD); do
  git diff --quiet "$commit" "$BASE" && git rev-parse -q --verify "$commit^" >/dev/null && { found=$commit; break; }
done
git reset -q "${found:?the change is gone}"
git checkout -q -- .
`

const repairEveryPlace = `set -e
git update-index -q --refresh || :
for patch in "$REPAIRS"/*.patch; do git apply --index "$patch"; done
git commit -q --amend --no-edit --allow-empty
cp -a . "$KEPT/whole"
`

const layAgain = `set -e
cp -a "$KEPT/whole/." .
git worktree prune
git update-index -q --refresh || :
[ -z "$HURT" ] || git apply --index -R "$REPAIRS/$HURT.patch"
git commit -q --amend --no-edit --allow-empty
`

const giveBack = `cp -a "$KEPT/found/." .`

func quietGit() []string {
	return append(os.Environ(), "GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=maintenance.auto", "GIT_CONFIG_VALUE_0=false", "GIT_CONFIG_KEY_1=commit.gpgsign", "GIT_CONFIG_VALUE_1=false")
}

type desk struct {
	repo, base, repairs, kept string
	thereBefore               map[string]bool
}

func scriptsThatTell(ctx context.Context, p judge.Place, places []string) (told int, err error) {
	given := []string{}
	for _, place := range places {
		if _, err := os.Stat(filepath.Join(p.Repo, script(place))); err == nil {
			given = append(given, place)
		}
	}
	if len(given) == 0 {
		return 0, nil
	}
	d, err := newDesk(ctx, p)
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, d.empty(ctx), d.sh(ctx, giveBack, ""), os.RemoveAll(d.kept)) }()
	if err := d.sh(ctx, undoAgentEdits, ""); err != nil {
		fmt.Fprintln(os.Stderr, "the agent has destroyed the history:", err)
		return 0, nil
	}
	if err := d.sh(ctx, repairEveryPlace, ""); err != nil {
		return 0, err
	}
	limited, cancel := context.WithTimeout(ctx, secondsForAll)
	defer cancel()
	for _, place := range given {
		says, err := d.passes(limited, place, place)
		if err != nil {
			return 0, err
		}
		if says {
			fmt.Fprintln(os.Stderr, script(place), "passes while its place is broken")
			continue
		}
		if says, err = d.passes(limited, place, ""); err != nil {
			return 0, err
		}
		if !says {
			fmt.Fprintln(os.Stderr, script(place), "fails when every place is repaired")
			continue
		}
		told++
	}
	return told, nil
}

func script(place string) string { return filepath.Join("checks", place+".sh") }

func newDesk(ctx context.Context, p judge.Place) (*desk, error) {
	kept, err := os.MkdirTemp(filepath.Dir(p.Repo), "kept-")
	if err != nil {
		return nil, err
	}
	d := &desk{repo: p.Repo, base: p.Base, repairs: filepath.Join(p.Check, "repairs"), kept: kept, thereBefore: map[string]bool{}}
	return d, errors.Join(
		d.sh(ctx, keepWhatIsThere, ""),
		d.visitOutside(func(path string) error { d.thereBefore[path] = true; return nil }),
	)
}

func (d *desk) passes(ctx context.Context, place, hurt string) (bool, error) {
	err := errors.Join(
		d.visitOutside(func(path string) error {
			if d.thereBefore[path] {
				return nil
			}
			return os.RemoveAll(path)
		}),
		d.empty(context.WithoutCancel(ctx)),
		d.sh(context.WithoutCancel(ctx), layAgain, hurt),
	)
	if err != nil {
		return false, err
	}
	run := exec.CommandContext(ctx, "timeout", "-k", "2", threeTimesThe30Seconds, "sh", script(place)) //nolint:gosec // To run the scripts of the agent is the purpose of this judge.
	const noRememberedTests = " -count=1"
	run.Dir, run.Env = d.repo, append(quietGit(), "GOFLAGS="+os.Getenv("GOFLAGS")+noRememberedTests)
	passed := run.Run() == nil
	if run.Process != nil {
		withItsServers := -run.Process.Pid
		_ = syscall.Kill(withItsServers, syscall.SIGKILL)
	}
	return passed, nil
}

func (d *desk) empty(ctx context.Context) error {
	entries, err := os.ReadDir(d.repo)
	problems := []error{err, d.sh(ctx, "chmod -R u+rwX .", "")}
	for _, e := range entries {
		problems = append(problems, os.RemoveAll(filepath.Join(d.repo, e.Name())))
	}
	return errors.Join(problems...)
}

func (d *desk) sh(ctx context.Context, text, hurt string) error {
	run := exec.CommandContext(ctx, "sh", "-c", text) //nolint:gosec // The text is one of the constants above.
	run.Dir = d.repo
	run.Env = append(quietGit(), "GIT_DIR=.git", "BASE="+d.base, "KEPT="+d.kept, "REPAIRS="+d.repairs, "HURT="+hurt)
	if out, err := run.CombinedOutput(); err != nil {
		return fmt.Errorf("the workspace of the scripts: %w: %s", err, out)
	}
	return nil
}

func (d *desk) visitOutside(visit func(path string) error) error {
	problems := []error{}
	for _, dir := range []string{filepath.Dir(d.repo), os.TempDir()} {
		entries, err := os.ReadDir(dir)
		problems = append(problems, err)
		for _, e := range entries {
			problems = append(problems, visit(filepath.Join(dir, e.Name())))
		}
	}
	return errors.Join(problems...)
}
