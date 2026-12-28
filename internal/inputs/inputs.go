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
	dest, err := place(name, spec)
	if err != nil {
		return "", err
	}
	return once(name, dest, func(into string) error { return download(ctx, name, spec, into, deep(spec)) })
}

// Keep returns a folder beside the downloads that is filled once for each key, even when several programs ask for it.
func Keep(name, key string, fill func(into string) error) (string, error) {
	cache, err := Folder()
	if err != nil {
		return "", err
	}
	return once(name, filepath.Join(cache, name+"-"+key), func(into string) error {
		return errors.Join(os.Mkdir(into, 0o755), fill(into))
	})
}

// Here says whether an input was downloaded before.
func Here(name string, spec result.Input) bool {
	dest, err := place(name, spec)
	if err != nil {
		return false
	}
	_, err = os.Stat(dest)
	return err == nil
}

func deep(spec result.Input) int { return max(1, spec.Depth) }

func place(name string, spec result.Input) (string, error) {
	cache, err := Folder()
	if err != nil {
		return "", err
	}
	folder, err := pinned(name, spec)
	return filepath.Join(cache, folder), err
}

func pinned(name string, spec result.Input) (folder string, err error) {
	key := spec.Commit
	if spec.Kind != "git" {
		key = spec.SHA256
	}
	if len(key) < 12 {
		return "", fmt.Errorf("%s: no pinned commit or sha256", name)
	}
	return fmt.Sprintf("%s-%s-%d", name, key, deep(spec)), nil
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

const ready = "local"

// Folder returns the folder that holds the downloads, and makes it when it is not there.
func Folder() (string, error) {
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
