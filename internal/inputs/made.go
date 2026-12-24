package inputs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const (
	made     = "made"
	building = 20 * time.Minute
	said     = ".said"
)

// Copies are the local folders of all inputs of a case, by name, in two copies whose files were created in opposite orders.
type Copies struct {
	First, Second map[string]string
	Made          result.Ordered[result.Made]
}

// All downloads the inputs of a case and makes the ones that are made from others, once for each copy.
func All(ctx context.Context, specs result.Ordered[result.Input]) (Copies, error) {
	first, second := make([]string, len(specs)), make([]string, len(specs))
	ready := make(map[string]chan struct{}, len(specs))
	place := make(map[string]int, len(specs))
	for i, e := range specs {
		ready[e.Key], place[e.Key] = make(chan struct{}), i
	}
	all, ctx := errgroup.WithContext(ctx)
	for i, e := range specs {
		all.Go(func() (err error) {
			if e.Value.Kind != made {
				if first[i], err = Fetch(ctx, e.Key, e.Value); err == nil {
					second[i], err = Twin(ctx, e.Key, e.Value)
				}
			} else {
				sources := [2]map[string]string{{}, {}}
				for _, name := range e.Value.From {
					select {
					case <-ready[name]:
						sources[0][name], sources[1][name] = first[place[name]], second[place[name]]
					case <-ctx.Done():
						return ctx.Err()
					}
				}
				first[i], second[i], err = makeTwice(ctx, e.Key, e.Value, sources)
			}
			if err == nil {
				close(ready[e.Key])
			}
			return err
		})
	}
	if err := all.Wait(); err != nil {
		return Copies{}, err
	}
	out := Copies{First: map[string]string{}, Second: map[string]string{}}
	for i, e := range specs {
		out.First[e.Key], out.Second[e.Key] = first[i], second[i]
		if e.Value.Kind == made {
			size, err := measure(first[i])
			if err != nil {
				return Copies{}, err
			}
			out.Made.Set(e.Key, size)
		}
	}
	return out, nil
}

func makeTwice(ctx context.Context, name string, spec result.Input, sources [2]map[string]string) (first, second string, err error) {
	var dirs, texts [2]string
	both, ctx := errgroup.WithContext(ctx)
	for i, from := range sources {
		both.Go(func() (err error) {
			dirs[i], texts[i], err = makeOnce(ctx, name, spec, from)
			return err
		})
	}
	if err := both.Wait(); err != nil {
		return "", "", err
	}
	if texts[0] != texts[1] {
		return "", "", fmt.Errorf("%s: not deterministic: its command printed different texts for two copies of the same files", name)
	}
	return dirs[0], dirs[1], nil
}

func makeOnce(ctx context.Context, name string, spec result.Input, sources map[string]string) (dir, text string, err error) {
	cache, err := Folder()
	if err != nil {
		return "", "", err
	}
	origin := make(map[string]string, len(sources))
	for source, path := range sources {
		origin[source] = filepath.Base(path)
	}
	recipe, err := json.Marshal([]any{sandbox.Image, spec.Run, origin})
	if err != nil {
		return "", "", err
	}
	sum := sha256.Sum256(recipe)
	dest := filepath.Join(cache, name+"-"+hex.EncodeToString(sum[:])+"-"+made)
	dir, err = once(name, dest, func(into string) error {
		if err := os.Mkdir(into, 0o755); err != nil {
			return err
		}
		box := sandbox.Box{Inputs: sources, Work: into, Workdir: "/work", Timeout: building}
		printed, code, err := box.Run(ctx, spec.Run, "")
		if err != nil {
			return err
		}
		if code != 0 {
			return fmt.Errorf("its command failed (exit %d): %s", code, tail(printed))
		}
		if err := os.WriteFile(dest+said, []byte(printed), 0o600); err != nil {
			return err
		}
		return normalise(into)
	})
	if err != nil {
		return "", "", err
	}
	printed, err := os.ReadFile(dest + said)
	return dir, string(printed), err
}

func tail(text string) string {
	const most = 300
	letters := []rune(text)
	return string(letters[max(0, len(letters)-most):])
}

func measure(dir string) (size result.Made, err error) {
	err = filepath.WalkDir(dir, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		info, err := entry.Info()
		if err == nil {
			size.Files++
			size.Bytes += info.Size()
		}
		return err
	})
	return size, err
}
