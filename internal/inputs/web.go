package inputs

import (
	"archive/tar"
	"bufio"
	"compress/bzip2"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const patience = 10 * time.Minute

var pauses = []time.Duration{
	5 * time.Second, 10 * time.Second, 20 * time.Second, 40 * time.Second,
	80 * time.Second, 90 * time.Second, 90 * time.Second, 90 * time.Second,
}

type busy struct {
	answer string
	wait   time.Duration
}

func (b busy) Error() string { return b.answer }

func patiently(ctx context.Context, attempt func() error) error {
	for try := 0; ; try++ {
		err := attempt()
		var later busy
		if !errors.As(err, &later) || try == len(pauses) {
			return err
		}
		select {
		case <-ctx.Done():
			return errors.Join(err, ctx.Err())
		case <-time.After(max(pauses[try], later.wait)):
		}
	}
}

func get(ctx context.Context, name string, spec result.Input, into string) error {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	raw := filepath.Join(into, name)
	here, err := nearby(spec, raw)
	if err == nil && !here {
		err = patiently(ctx, func() error { return either(ctx, spec, raw) })
	}
	if err != nil {
		return err
	}
	if spec.Kind == "file" {
		return os.Chmod(raw, 0o755)
	}
	packed := into + ".download"
	if err := os.Rename(raw, packed); err != nil {
		return err
	}
	return errors.Join(Unpack(packed, into), os.Remove(packed))
}

func nearby(spec result.Input, into string) (bool, error) {
	cache, err := Folder()
	if err != nil {
		return false, err
	}
	file, err := os.Open(filepath.Join(cache, ready, spec.SHA256))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, errors.Join(save(file, into, spec.SHA256), file.Close())
}

func ask(ctx context.Context, spec result.Input, into string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, spec.URL, http.NoBody)
	if err != nil {
		return err
	}
	request.Header.Set("Accept-Encoding", "identity")
	request.Header.Set("User-Agent", "aibench")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	answer := fmt.Sprintf("%s answered %s", spec.URL, response.Status)
	switch {
	case response.StatusCode == http.StatusOK:
		return save(response.Body, into, spec.SHA256)
	case response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= http.StatusInternalServerError:
		seconds, _ := strconv.Atoi(response.Header.Get("Retry-After"))
		return busy{answer, time.Duration(seconds) * time.Second}
	default:
		return errors.New(answer)
	}
}

func save(from io.Reader, name, want string) error {
	file, err := os.Create(name)
	if err != nil {
		return err
	}
	sum := sha256.New()
	_, err = io.Copy(io.MultiWriter(file, sum), from)
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	if got := hex.EncodeToString(sum.Sum(nil)); got != want {
		return fmt.Errorf("sha256 is %s, the case pins %s", got, want)
	}
	return nil
}

// Unpack writes the files of a tar archive, packed or plain, below a folder that exists.
func Unpack(packed, into string) error {
	file, err := os.Open(packed)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	root, err := os.OpenRoot(into)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	plain, err := decompress(bufio.NewReader(file))
	if err != nil {
		return err
	}
	for archive := tar.NewReader(plain); ; {
		entry, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := extract(root, entry, archive); err != nil {
			return fmt.Errorf("%s: %w", entry.Name, err)
		}
	}
}

func decompress(from *bufio.Reader) (io.Reader, error) {
	magic, err := from.Peek(3)
	if err != nil {
		return nil, err
	}
	switch {
	case magic[0] == 0x1f && magic[1] == 0x8b:
		return gzip.NewReader(from)
	case string(magic) == "BZh":
		return bzip2.NewReader(from), nil
	default:
		return from, nil
	}
}

func extract(root *os.Root, entry *tar.Header, content io.Reader) error {
	name := path.Clean(strings.TrimLeft(entry.Name, "/"))
	if entry.Typeflag == tar.TypeDir {
		return root.MkdirAll(name, 0o755)
	}
	if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
		return err
	}
	switch entry.Typeflag {
	case tar.TypeReg:
		file, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644|entry.FileInfo().Mode().Perm()&0o111)
		if err != nil {
			return err
		}
		_, err = io.CopyN(file, content, entry.Size)
		return errors.Join(err, file.Close())
	case tar.TypeSymlink:
		if path.IsAbs(entry.Linkname) || !filepath.IsLocal(path.Join(path.Dir(name), entry.Linkname)) {
			return fmt.Errorf("the link to %s leaves the archive", entry.Linkname)
		}
		return root.Symlink(entry.Linkname, name)
	case tar.TypeLink:
		return root.Link(path.Clean(entry.Linkname), name)
	case tar.TypeXGlobalHeader:
		return nil
	default:
		return fmt.Errorf("unsupported kind of entry %q", entry.Typeflag)
	}
}
