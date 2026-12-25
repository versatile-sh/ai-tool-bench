package inputs

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"os"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

var filesOfGitHub, repositoriesOfGitHub = "https://raw.githubusercontent.com/", "https://github.com/"

func either(ctx context.Context, spec result.Input, into string) error {
	err := ask(ctx, spec, into)
	var later busy
	if errors.As(err, &later) && fromRepository(ctx, spec, into) == nil {
		return nil
	}
	return err
}

func fromRepository(ctx context.Context, spec result.Input, into string) error {
	address, found := strings.CutPrefix(spec.URL, filesOfGitHub)
	parts := strings.SplitN(address, "/", 4)
	if !found || len(parts) < 4 {
		return errors.New("not one file of a repository on GitHub")
	}
	name, err := url.PathUnescape(parts[3])
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "aibench-file-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	for _, step := range [][]string{
		{"init", "-q", "--bare", "--template="},
		{"remote", "add", "origin", repositoriesOfGitHub + parts[0] + "/" + parts[1]},
		{"config", "remote.origin.promisor", "true"},
		{"config", "remote.origin.partialclonefilter", "tree:0"},
		{"fetch", "-q", "--depth", "1", "--filter=tree:0", "origin", parts[2]},
	} {
		if err := git(ctx, dir, step...); err != nil {
			return err
		}
	}
	content, err := gitOutput(ctx, dir, "cat-file", "blob", "FETCH_HEAD:"+name)
	if err != nil {
		return err
	}
	return save(bytes.NewReader(content), into, spec.SHA256)
}
