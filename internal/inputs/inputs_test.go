package inputs

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func serve(t *testing.T, body []byte) (spec result.Input, asked *atomic.Int32) {
	t.Helper()
	asked = new(atomic.Int32)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked.Add(1)
		_, _ = w.Write(body)
	}))
	t.Cleanup(server.Close)
	sum := sha256.Sum256(body)
	return result.Input{Kind: "file", URL: server.URL, SHA256: hex.EncodeToString(sum[:])}, asked
}

func cacheIn(t *testing.T, dir string) {
	t.Helper()
	UseCache(dir)
	t.Cleanup(func() { UseCache("") })
}

func archive(t *testing.T, entries ...tar.Header) []byte {
	t.Helper()
	var out bytes.Buffer
	zip := gzip.NewWriter(&out)
	w := tar.NewWriter(zip)
	for _, entry := range entries {
		if entry.Typeflag == tar.TypeReg {
			entry.Size = 4
		}
		if err := w.WriteHeader(&entry); err != nil {
			t.Fatal(err)
		}
		if entry.Typeflag == tar.TypeReg {
			_, _ = w.Write([]byte("text"))
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zip.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestAPackedAnswerKeepsTheBytesThatWerePinned(t *testing.T) {
	cacheIn(t, t.TempDir())
	packed := archive(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.UserAgent() != "aibench" {
			t.Errorf("the download names itself %q", r.UserAgent())
		}
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(packed)
	}))
	t.Cleanup(server.Close)
	sum := sha256.Sum256(packed)
	dir, err := Fetch(t.Context(), "page", result.Input{Kind: "file", URL: server.URL, SHA256: hex.EncodeToString(sum[:])})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "page")); err != nil || !bytes.Equal(got, packed) {
		t.Errorf("the saved bytes differ from the answer: %v", err)
	}
}

func TestADownloadHappensOnceForParallelCases(t *testing.T) {
	cacheIn(t, t.TempDir())
	spec, asked := serve(t, []byte("#!/bin/sh\n"))
	var wait sync.WaitGroup
	for range 8 {
		wait.Go(func() {
			dir, err := Fetch(t.Context(), "tool", spec)
			if err != nil {
				t.Error(err)
				return
			}
			info, err := os.Stat(filepath.Join(dir, "tool"))
			if err != nil || info.Mode().Perm() != 0o755 || !info.ModTime().Equal(moment) {
				t.Errorf("got %v, %v", info, err)
			}
		})
	}
	wait.Wait()
	if asked.Load() != 1 {
		t.Errorf("downloaded %d times", asked.Load())
	}
}

func TestOnlyAFinishedDownloadIsHere(t *testing.T) {
	cacheIn(t, t.TempDir())
	spec, asked := serve(t, []byte("text"))
	if Here("page", spec) || Here("page", result.Input{Kind: "git"}) {
		t.Error("a download that nobody made is here")
	}
	if _, err := Fetch(t.Context(), "page", spec); err != nil {
		t.Fatal(err)
	}
	if !Here("page", spec) || asked.Load() != 1 {
		t.Errorf("the download is not here, asked %d times", asked.Load())
	}
}

func TestADifferentDownloadIsRefusedAndNotKept(t *testing.T) {
	cacheIn(t, t.TempDir())
	spec, asked := serve(t, []byte("changed"))
	spec.SHA256 = strings.Repeat("0", 64)
	for range 2 {
		if _, err := Fetch(t.Context(), "tool", spec); err == nil || !strings.Contains(err.Error(), "the case pins") {
			t.Errorf("got %v", err)
		}
	}
	if asked.Load() != 2 {
		t.Error("the refused download stayed in the cache")
	}
}

func inAHurry(t *testing.T) {
	t.Helper()
	usual := pauses
	pauses = slices.Repeat([]time.Duration{time.Millisecond}, len(usual))
	t.Cleanup(func() { pauses = usual })
}

func TestAServerMayBeBusyForSevenMinutes(t *testing.T) {
	var all time.Duration
	for _, pause := range pauses {
		all += pause
	}
	if all < 7*time.Minute || all > patience-time.Minute {
		t.Errorf("we wait for %s, and stop after %s", all, patience)
	}
}

func TestABusyServerOfARepositoryIsAskedAgainAndAClearNoIsNot(t *testing.T) {
	inAHurry(t)
	cacheIn(t, t.TempDir())
	for code, want := range map[int]int32{http.StatusServiceUnavailable: int32(len(pauses)) + 1, http.StatusTooManyRequests: int32(len(pauses)) + 1, http.StatusNotFound: 1} {
		var asked atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			asked.Add(1)
			w.WriteHeader(code)
		}))
		t.Cleanup(server.Close)
		_, err := Fetch(t.Context(), fmt.Sprint("code-", code), result.Input{Kind: "git", URL: server.URL + "/code.git", Commit: strings.Repeat("a", 40)})
		if err == nil || asked.Load() != want {
			t.Errorf("a server that answers %d was asked %d times, not %d: %v", code, asked.Load(), want, err)
		}
	}
}

func TestAFileThatGitHubRefusesComesFromItsRepository(t *testing.T) {
	inAHurry(t)
	cacheIn(t, t.TempDir())
	spec := repository(t)
	dir, home := strings.TrimPrefix(spec.URL, "file://"), t.TempDir()
	if err := errors.Join(git(t.Context(), dir, "config", "uploadpack.allowFilter", "true"), os.Mkdir(filepath.Join(home, "somebody"), 0o755), os.Symlink(dir, filepath.Join(home, "somebody", "code"))); err != nil {
		t.Fatal(err)
	}
	code, asked := http.StatusServiceUnavailable, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked++
		w.WriteHeader(code)
	}))
	t.Cleanup(server.Close)
	files, repositories := filesOfGitHub, repositoriesOfGitHub
	filesOfGitHub, repositoriesOfGitHub = server.URL+"/", "file://"+home+"/"
	defer func() { filesOfGitHub, repositoriesOfGitHub = files, repositories }()
	right, all := sha256.Sum256([]byte("one\ntwo\n")), len(pauses)+1
	for name, c := range map[string]struct {
		code, asked  int
		path, sha256 string
		fine         bool
	}{
		"a busy server":       {503, 1, "plain%2Etxt", hex.EncodeToString(right[:]), true},
		"another file":        {503, all, "plain.txt", strings.Repeat("0", 64), false},
		"a file nobody has":   {429, all, "missing.txt", hex.EncodeToString(right[:]), false},
		"a server says no":    {404, 1, "plain.txt", hex.EncodeToString(right[:]), false},
		"no file, but a repo": {503, all, "", hex.EncodeToString(right[:]), false},
	} {
		code, asked = c.code, 0
		into, err := Fetch(t.Context(), strings.ReplaceAll(name, " ", "-"), result.Input{Kind: "file", URL: server.URL + "/somebody/code/" + spec.Commit + "/" + c.path, SHA256: c.sha256})
		if asked != c.asked || (err == nil) != c.fine {
			t.Errorf("%s: asked %d times, %v", name, asked, err)
		}
		if text, _ := os.ReadFile(filepath.Join(into, strings.ReplaceAll(name, " ", "-"))); c.fine && string(text) != "one\ntwo\n" {
			t.Errorf("%s: got %q", name, text)
		}
	}
}

func TestABusyServerIsAskedAgainAndAClearNoIsNot(t *testing.T) {
	inAHurry(t)
	cacheIn(t, t.TempDir())
	sum := sha256.Sum256([]byte("text"))
	for name, c := range map[string]struct {
		answers []int
		pause   string
		asked   int32
		want    string
	}{
		"busy twice":     {[]int{429, 503, 200}, "", 3, ""},
		"names its wait": {[]int{429, 200}, "1", 2, ""},
		"always busy":    {[]int{429}, "", int32(len(pauses)) + 1, "429 Too Many Requests"},
		"a clear no":     {[]int{404}, "", 1, "404 Not Found"},
	} {
		t.Run(name, func(t *testing.T) {
			var asked atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				code := c.answers[min(int(asked.Add(1)), len(c.answers))-1]
				if w.Header().Set("Retry-After", c.pause); code != http.StatusOK {
					w.WriteHeader(code)
				}
				_, _ = w.Write([]byte("text"))
			}))
			t.Cleanup(server.Close)
			began := time.Now()
			_, err := Fetch(t.Context(), strings.ReplaceAll(name, " ", "-"), result.Input{Kind: "file", URL: server.URL, SHA256: hex.EncodeToString(sum[:])})
			if asked.Load() != c.asked || (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
				t.Errorf("asked %d times, %v", asked.Load(), err)
			}
			if c.pause != "" && time.Since(began) < time.Second {
				t.Errorf("the server wanted %s s, and was asked again after %s", c.pause, time.Since(began))
			}
		})
	}
}

func TestAnArchiveKeepsOnlyTheExecutableBit(t *testing.T) {
	cacheIn(t, t.TempDir())
	spec, _ := serve(t, archive(
		t,
		tar.Header{Name: "./bin/", Typeflag: tar.TypeDir, Mode: 0o700},
		tar.Header{Name: "./bin/run", Typeflag: tar.TypeReg, Mode: 0o700},
		tar.Header{Name: "deep/read", Typeflag: tar.TypeReg, Mode: 0o666},
		tar.Header{Name: "deep/link", Typeflag: tar.TypeSymlink, Linkname: "../bin/run"},
	))
	spec.Kind = "archive"
	dir, err := Fetch(t.Context(), "pack", spec)
	if err != nil {
		t.Fatal(err)
	}
	checkTree(t, dir, map[string]fs.FileMode{
		".": fs.ModeDir | 0o755, "bin": fs.ModeDir | 0o755, "bin/run": 0o755,
		"deep": fs.ModeDir | 0o755, "deep/read": 0o644, "deep/link": fs.ModeSymlink,
	})
}

func checkTree(t *testing.T, dir string, want map[string]fs.FileMode) {
	t.Helper()
	seen := 0
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name, _ := filepath.Rel(dir, path)
		if name == ".git" {
			return fs.SkipDir
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		mode := info.Mode()
		if mode&fs.ModeSymlink != 0 {
			mode = fs.ModeSymlink
		}
		if expected, known := want[name]; !known || expected != mode {
			t.Errorf("%s has mode %v, want %v", name, mode, want[name])
		}
		if !info.ModTime().Equal(moment) {
			t.Errorf("%s has the time %v", name, info.ModTime())
		}
		seen++
		return nil
	})
	if err != nil || seen != len(want) {
		t.Errorf("found %d entries of %d: %v", seen, len(want), err)
	}
}

func TestAnArchiveCannotWriteOutsideItsFolder(t *testing.T) {
	for name, entries := range map[string][]tar.Header{
		"parent":        {{Name: "../out", Typeflag: tar.TypeReg}},
		"absolute link": {{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"}},
		"climbing link": {{Name: "a/link", Typeflag: tar.TypeSymlink, Linkname: "../../out"}},
		"device":        {{Name: "null", Typeflag: tar.TypeChar}},
	} {
		t.Run(name, func(t *testing.T) {
			cache := t.TempDir()
			cacheIn(t, cache)
			spec, _ := serve(t, archive(t, entries...))
			spec.Kind = "archive"
			if dir, err := Fetch(t.Context(), "pack", spec); err == nil {
				t.Errorf("accepted at %s", dir)
			}
			left, _ := filepath.Glob(filepath.Join(cache, layout, "*"))
			for _, path := range left {
				if !strings.HasSuffix(path, ".lock") {
					t.Errorf("%s was left behind", path)
				}
			}
		})
	}
}

func repository(t *testing.T) result.Input {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "plain.txt"), []byte("one\ntwo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "run.sh"), []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, step := range [][]string{
		{"init", "-q"}, {"config", "user.name", "a"}, {"config", "user.email", "a@b"}, {"config", "commit.gpgsign", "false"},
		{"add", "."}, {"commit", "-q", "-m", "x"},
	} {
		if err := git(t.Context(), dir, step...); err != nil {
			t.Fatal(err)
		}
	}
	commit, err := exec.CommandContext(t.Context(), "git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	return result.Input{Kind: "git", URL: "file://" + dir, Commit: strings.TrimSpace(string(commit)), Depth: 5}
}

func TestTheSettingsOfTheHostDoNotReachARepository(t *testing.T) {
	spec := repository(t)
	home := t.TempDir()
	hook := filepath.Join(home, "template", "hooks")
	if err := os.MkdirAll(hook, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hook, "post-checkout"), []byte("#!/bin/sh\necho hooked > hooked\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	settings := "[core]\n\tautocrlf = true\n\tabbrev = 5\n\tuntrackedCache = true\n\tfsmonitor = true\n\tattributesFile = ~/attributes\n" +
		"\texcludesFile = ~/ignored\n[feature]\n\tmanyFiles = true\n[commit]\n\ttemplate = ~/message\n" +
		"[init]\n\ttemplateDir = ~/template\n[alias]\n\tst = status\n[fetch]\n\twriteCommitGraph = true\n"
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "attributes"), []byte("* text eol=crlf\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("GIT_DIR", filepath.Join(home, "elsewhere"))
	cacheIn(t, t.TempDir())
	dir, err := Fetch(t.Context(), "code", spec)
	if err != nil {
		t.Fatal(err)
	}
	checkTree(t, dir, map[string]fs.FileMode{".": fs.ModeDir | 0o755, "plain.txt": 0o644, "run.sh": 0o755})
	if raw, _ := os.ReadFile(filepath.Join(dir, "plain.txt")); string(raw) != "one\ntwo\n" {
		t.Errorf("the line endings changed: %q", raw)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git", "hooks")); err == nil {
		t.Error("a hook of the host was installed")
	}
	plain := result.Input{Kind: spec.Kind, URL: spec.URL, Commit: spec.Commit, Depth: spec.Depth}
	for _, key := range []string{"HOME", "GIT_DIR"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	cacheIn(t, t.TempDir())
	clean, err := Fetch(t.Context(), "code", plain)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"config", "HEAD"} {
		here, _ := os.ReadFile(filepath.Join(dir, ".git", file))
		there, _ := os.ReadFile(filepath.Join(clean, ".git", file))
		if len(here) == 0 || !bytes.Equal(here, there) {
			t.Errorf(".git/%s depends on the host:\n%s\n%s", file, here, there)
		}
	}
	index, _ := os.ReadFile(filepath.Join(dir, ".git", "index"))
	if bytes.Contains(index, []byte("UNTR")) || bytes.Contains(index, []byte("FSMN")) {
		t.Error("the index carries a cache asked for by the host")
	}
	if err := git(t.Context(), dir, "diff-files", "--quiet"); err != nil {
		t.Errorf("the index does not know the normalised files: %v", err)
	}
}

func TestTheTwinHasTheSameFilesInAnotherOrder(t *testing.T) {
	cacheIn(t, t.TempDir())
	spec := repository(t)
	dir, err := Twin(t.Context(), "code", spec)
	if err != nil {
		t.Fatal(err)
	}
	checkTree(t, dir, map[string]fs.FileMode{".": fs.ModeDir | 0o755, "plain.txt": 0o644, "run.sh": 0o755})
	if err := git(t.Context(), dir, "diff-files", "--quiet"); err != nil {
		t.Errorf("the index of the copy does not know its files: %v", err)
	}
	original, err := Fetch(t.Context(), "code", spec)
	if err != nil || original == dir {
		t.Fatalf("got %s, %v", original, err)
	}
}

func TestTheFilesOfACopyAreCreatedFromTheLastToTheFirst(t *testing.T) {
	from, into := t.TempDir(), filepath.Join(t.TempDir(), "copy")
	for _, name := range []string{"a", "z"} {
		if err := os.WriteFile(filepath.Join(from, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := unix.Mknod(filepath.Join(from, "m"), unix.S_IFSOCK|0o644, 0); err != nil {
		t.Fatal(err)
	}
	if err := mirror(t.Context(), from, into); err == nil {
		t.Fatal("a socket cannot be copied")
	}
	if entries, _ := os.ReadDir(into); len(entries) != 1 || entries[0].Name() != "z" {
		t.Errorf("before the file in the middle the copy had %v", entries)
	}
}

func TestAFileNamedByItsSumIsTakenBeforeTheAddress(t *testing.T) {
	dir := t.TempDir()
	UseCache(dir)
	t.Cleanup(func() { UseCache("") })
	cache, err := Folder()
	if err != nil {
		t.Fatal(err)
	}
	content := []byte("a release candidate")
	sum := sha256.Sum256(content)
	spec := result.Input{Kind: "file", URL: "http://127.0.0.1:1/nothing", SHA256: hex.EncodeToString(sum[:])}
	if err := errors.Join(os.Mkdir(filepath.Join(cache, ready), 0o755), os.WriteFile(filepath.Join(cache, ready, spec.SHA256), content, 0o600)); err != nil {
		t.Fatal(err)
	}
	got, err := Fetch(t.Context(), "candidate", spec)
	if err != nil {
		t.Fatal(err)
	}
	if read, err := os.ReadFile(filepath.Join(got, "candidate")); err != nil || string(read) != string(content) {
		t.Errorf("%q, %v", read, err)
	}
}
