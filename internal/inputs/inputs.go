// Package inputs downloads the pinned public inputs of a case and removes every trace of the host from them.
package inputs

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"

	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const layout = "v2"

var chosen string

// UseCache keeps the downloads in another folder; without it they are in .cache/inputs of the repository.
// Call it before the first Fetch.
func UseCache(dir string) {
	chosen = dir
}

// Fetch returns the local folder of one input and downloads it once, even when several programs ask for it.
func Fetch(ctx context.Context, name string, spec result.Input) (dir string, err error) {
	cache, err := folder()
	if err != nil {
		return "", err
	}
	key, depth := spec.Commit, max(1, spec.Depth)
	if spec.Kind != "git" {
		key = spec.SHA256
	}
	if len(key) < 12 {
		return "", fmt.Errorf("%s: no pinned commit or sha256", name)
	}
	dest := filepath.Join(cache, fmt.Sprintf("%s-%s-%d", name, key, depth))
	return once(name, dest, func(into string) error { return download(ctx, name, spec, into, depth) })
}

func once(name, dest string, fill func(into string) error) (string, error) {
	unlock, err := lock(dest + ".lock")
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	defer unlock()
	if _, err := os.Stat(dest); err == nil {
		return dest, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	partial := dest + ".partial"
	if err := os.RemoveAll(partial); err != nil {
		return "", err
	}
	if err := fill(partial); err != nil {
		return "", errors.Join(fmt.Errorf("%s: %w", name, err), os.RemoveAll(partial))
	}
	return dest, os.Rename(partial, dest)
}

func folder() (string, error) {
	dir := chosen
	if dir == "" {
		root, err := repo.Root()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(root, ".cache", "inputs")
	}
	dir, err := filepath.Abs(filepath.Join(dir, layout))
	if err != nil {
		return "", err
	}
	return dir, os.MkdirAll(dir, 0o755)
}

func lock(name string) (unlock func(), err error) {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	for {
		err = unix.Flock(int(file.Fd()), unix.LOCK_EX)
		if !errors.Is(err, unix.EINTR) {
			break
		}
	}
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return func() { _ = file.Close() }, nil
}

func download(ctx context.Context, name string, spec result.Input, into string, depth int) error {
	if err := os.Mkdir(into, 0o755); err != nil {
		return err
	}
	switch spec.Kind {
	case "git":
		if err := clone(ctx, spec, into, depth); err != nil {
			return err
		}
		if err := normalise(into); err != nil {
			return err
		}
		return refresh(ctx, into)
	case "file", "archive":
		if err := get(ctx, name, spec, into); err != nil {
			return err
		}
		return normalise(into)
	default:
		return fmt.Errorf("unknown input kind %q", spec.Kind)
	}
}
