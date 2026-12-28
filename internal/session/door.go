package session

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/mapdoor"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const (
	reachedLine  = `{"aibench":"reached"}`
	repliesDir   = "replies"
	doorInput    = "door"
	clientInput  = "mapdoor"
	clientSource = "cmd/mapdoor-client"
)

func (t Task) person() Person {
	if t.Person == nil {
		return Person{}
	}
	return *t.Person
}

func (c *cell) writeReplies() error {
	if len(c.task.Then) == 0 || c.talk == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Join(c.work, repliesDir), 0o755); err != nil {
		return err
	}
	for _, turn := range c.talk.turns {
		if err := writeBelow(c.work, filepath.Join(repliesDir, strconv.Itoa(turn.Turn)+".txt"), []byte(turn.Agent)); err != nil {
			return err
		}
	}
	return nil
}

func client(ctx context.Context) (string, error) {
	root, err := repo.Root()
	if err != nil {
		return "", err
	}
	sources := []string{filepath.Join(root, clientSource), filepath.Join(root, "internal", "mapdoor")}
	key, err := hashOf(nil, sources)
	if err != nil {
		return "", err
	}
	return inputs.Keep(clientInput, key, func(into string) error {
		return repo.Build(ctx, sources[0], filepath.Join(into, "mapdoor-client"))
	})
}

func (r *Recorder) door(ctx context.Context, c *cell, box *sandbox.Box) (closed func() error, err error) {
	found, err := filepath.Glob(filepath.Join(c.work, c.arm.Door))
	if err != nil || len(found) != 1 {
		return nil, fmt.Errorf("%s: %d installed units match %q: %w", c.arm.Name, len(found), c.arm.Door, err)
	}
	folder, err := os.MkdirTemp("", "door-")
	if err != nil {
		return nil, err
	}
	drop := func() error { return os.RemoveAll(folder) }
	defer func() {
		if err != nil {
			closed, err = nil, errors.Join(err, drop())
		}
	}()
	unit, made, sockets := filepath.Join(folder, "unit"), filepath.Join(folder, "map"), filepath.Join(folder, "socket")
	if err := errors.Join(copyTree(found[0], unit), os.Mkdir(made, 0o700), os.Mkdir(sockets, 0o700)); err != nil {
		return nil, err
	}
	tool, err := mapdoor.ReadTool(filepath.Join(unit, "unit.toml"))
	if err != nil {
		return nil, err
	}
	built, err := client(ctx)
	if err != nil {
		return nil, err
	}
	d := &mapdoor.Door{Tool: tool, Unit: filepath.Join(unit, "files"), User: fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()),
		Project: filepath.Join(c.work, "repo"), Inside: "/work/repo", Map: made, CPUs: strings.Join(c.task.place, ",")}
	if err := d.Open(ctx); err != nil {
		return nil, err
	}
	l, err := mapdoor.Listen(ctx, filepath.Join(sockets, "map.sock"))
	if err != nil {
		return nil, errors.Join(err, d.Close())
	}
	served := make(chan error, 1)
	go func() { served <- d.Serve(context.WithoutCancel(ctx), l) }()
	box.Inputs = maps.Clone(box.Inputs)
	box.Inputs[doorInput], box.Inputs[clientInput] = sockets, built
	return func() error { return errors.Join(l.Close(), <-served, d.Close(), drop()) }, nil
}
