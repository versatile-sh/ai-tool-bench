package inputs

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// Twin returns a second copy of an input whose files were created in the opposite order.
// A command that prints files in the order of the disk gives another text there.
func Twin(ctx context.Context, name string, spec result.Input) (dir string, err error) {
	original, err := Fetch(ctx, name, spec)
	if err != nil {
		return "", err
	}
	return once(name, original+".twin", func(into string) error {
		if err := mirror(ctx, original, into); err != nil {
			return err
		}
		if err := normalise(into); err != nil || spec.Kind != "git" {
			return err
		}
		return refresh(ctx, into)
	})
}

func mirror(ctx context.Context, from, into string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Mkdir(into, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(from)
	if err != nil {
		return err
	}
	for i := len(entries) - 1; i >= 0; i-- {
		entry := entries[i]
		source, target := filepath.Join(from, entry.Name()), filepath.Join(into, entry.Name())
		switch {
		case entry.IsDir():
			err = mirror(ctx, source, target)
		case entry.Type()&fs.ModeSymlink != 0:
			var link string
			if link, err = os.Readlink(source); err == nil {
				err = os.Symlink(link, target)
			}
		default:
			err = duplicate(source, target)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func duplicate(source, target string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}
