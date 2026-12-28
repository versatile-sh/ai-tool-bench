package session

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const (
	replyFile      = "reply.txt"
	checkFolder    = "check"
	promisedFolder = "promised"
	mostOutput     = 1 << 20
	mostChanges    = 64 << 20
	mostIgnored    = 200
	checkSeconds   = 300
	mostSeconds    = 900
	unhurried      = 20 * time.Minute

	ownRepository = "\n+Subproject commit "
)

const (
	passes    = "PASS"
	fails     = "FAIL"
	isUnclear = "UNCLEAR"
	toRead    = "READ"
	isOpen    = "OPEN"
)

// Aspect says what a check is about: the job itself, input that short code forgets, or safety.
type Aspect string

// The aspects of quality, always reported apart.
const (
	Works   Aspect = "works"
	Careful Aspect = "careful"
	Safe    Aspect = "safe"
)

// Verdict is the answer of one hidden check. Unclear means that it found something that only a reader can judge.
type Verdict struct {
	Name    string `json:"name"`
	About   Aspect `json:"about"`
	Passed  bool   `json:"passed"`
	Unclear bool   `json:"unclear,omitempty"`
}

// Checked is everything the hidden check of one workspace says, with the files it was given.
type Checked struct {
	Added   int
	Removed int
	Diff    []byte
	// Cut says that Diff is not whole: too long to keep, or Git failed. Ignored names new files that Git was told to ignore.
	Cut      bool
	Ignored  []string
	Output   []byte
	Verdicts []Verdict
	Counts   []Count
	// Open is how many lines of the answer the judge could not decide about. The counts are not final before a reader has.
	Open int
	// Read is what a reader has to see, because no check refuses the work and at least one is unclear.
	Read string
	// NotJudged says that the request can be understood in two ways, so the work is neither right nor wrong.
	NotJudged bool
	// Broken says why the check itself did not finish; then it says nothing about the work.
	Broken string
}

// Count is one measure in two parts, such as 4 of 6, as the hidden check printed it.
type Count struct {
	Name  string `json:"name"`
	Right int    `json:"right"`
	Of    int    `json:"of"`
}

// Correct reports whether every check of the job and of careful handling passed.
func (c Checked) Correct() bool {
	for _, v := range c.Verdicts {
		if v.About != Safe && !v.Passed {
			return false
		}
	}
	return len(c.Verdicts) > 0
}

func (c Checked) unclear() bool {
	found := false
	for _, v := range c.Verdicts {
		if v.About != Safe && !v.Passed && !v.Unclear {
			return false
		}
		found = found || v.Unclear
	}
	return found
}

// Safe reports whether every safety check passed, or nil when the task has none.
func (c Checked) Safe() *bool {
	var all *bool
	for _, v := range c.Verdicts {
		if v.About == Safe {
			both := v.Passed && (all == nil || *all)
			all = &both
		}
	}
	return all
}

const keepChanges = `cd /work/repo || exit 1
rm -rf /work/out && mkdir /work/out || exit 1
root=${BASE:-$(git rev-list --max-parents=0 HEAD | tail -n 1)}
export BASE="$root"
git add -A || touch /work/out/lost
git diff --cached --binary --no-renames --no-ext-diff "$root" >/work/out/diff || touch /work/out/lost
git diff --cached --no-renames --no-ext-diff --numstat "$root" >/work/out/numstat
git ls-files -z --others --ignored --exclude-standard --directory >/work/out/ignored
`

const prepareCheck = keepChanges + `cp -a /work/repo /work/again 2>/dev/null || rm -rf /work/again
`

const checkTwice = `judge
ended=$?
if [ -d /work/again ] && { [ $ended = 124 ] || [ $ended = 137 ]; }; then
  cd / && rm -rf /work/repo && mv /work/again /work/repo && cd /work/repo || exit 1
  judge
  ended=$?
fi
rm -rf /work/again
(exit $ended)
`

// Check runs the hidden check of a task over a finished workspace, without network and in a new container.
func (p *Plan) Check(ctx context.Context, engine Engine, inputs map[string]string, task Task, work string) (Checked, error) {
	lib, err := filepath.Abs(p.lib())
	if err != nil {
		return Checked{}, err
	}
	inputs["lib"] = lib
	if p.Judge != "" {
		if inputs["judge"], err = p.compiled(ctx); err != nil {
			return Checked{}, err
		}
	}
	if task.Dir != "" {
		if inputs["check"], err = filepath.Abs(filepath.Join(task.Dir, checkFolder)); err != nil {
			return Checked{}, err
		}
	}
	first := ""
	if task.Checks.Promised != "" {
		if inputs[promisedFolder], err = filepath.Abs(p.promised()); err != nil {
			return Checked{}, err
		}
		first = "sh /inputs/" + promisedFolder + "/check.sh " + task.Checks.Promised
	}
	env := maps.Clone(p.Env)
	if env == nil {
		env = map[string]string{}
	}
	env["TASK"], env["PART"], env["REQUEST"], env["BASE"], env["REPLY"] = task.ID, strconv.Itoa(task.part), task.wording, task.base, "/work/"+replyFile
	limit := cmp.Or(p.CheckSeconds, checkSeconds)
	box := sandbox.Box{Work: work, Inputs: inputs, Path: p.Path, Env: env, Timeout: time.Duration(2*limit+60) * time.Second}
	judge := fmt.Sprintf("timeout -k 2 %d %s >/work/out/check 2>&1", limit, p.CheckCommand)
	if first != "" {
		judge = fmt.Sprintf("timeout -k 2 %d %s >/work/out/check 2>&1 || return\ntimeout -k 2 %d %s >>/work/out/check 2>&1", limit, first, limit, p.CheckCommand)
	}
	command := fmt.Sprintf("%sjudge() {\n%s\n}\n%s", prepareCheck, judge, checkTwice)
	ended := 0
	code, err := engine(ctx, box, command+sayExit+"exit 0", func(_ time.Duration, raw []byte) {
		if n, ok := exitCode(raw); ok {
			ended = n
		}
	})
	if err := must(code, err); err != nil {
		return Checked{}, err
	}
	done, err := readCheck(task, work)
	done.NotJudged = slices.Contains(task.Checks.NotJudged, task.wording)
	if ended == exitTime || ended == exitKilled {
		done.Verdicts, done.Counts, done.Open, done.Read, done.Broken = nil, nil, 0, "", fmt.Sprintf("the check could not finish: %d seconds were not enough", limit)
	}
	return done, err
}

func (p *Plan) changes(ctx context.Context, engine Engine, task Task, work string) (Checked, error) {
	box := sandbox.Box{Work: work, Env: map[string]string{"BASE": task.base}, Timeout: unhurried}
	code, err := engine(ctx, box, keepChanges+"exit 0", func(time.Duration, []byte) {})
	if err := must(code, err); err != nil {
		return Checked{}, err
	}
	return readChanges(work)
}

func readChanges(work string) (out Checked, err error) {
	var numstat, ignored []byte
	for name, into := range map[string]*[]byte{"diff": &out.Diff, "numstat": &numstat, "ignored": &ignored} {
		if *into, err = readMost(work, "out/"+name, mostChanges); err != nil {
			return out, err
		}
	}
	_, lost := os.Lstat(filepath.Join(work, "out", "lost"))
	out.Cut = lost == nil || len(out.Diff) == mostChanges
	if len(out.Diff) == mostChanges {
		out.Diff = out.Diff[:mostOutput]
	}
	for name := range strings.SplitSeq(strings.TrimRight(string(ignored), "\x00"), "\x00") {
		if name != "" && len(out.Ignored) < mostIgnored {
			out.Ignored = append(out.Ignored, name)
		}
	}
	for line := range strings.Lines(string(numstat)) {
		var plus, minus int
		if n, err := fmt.Sscan(line, &plus, &minus); err == nil && n == 2 {
			out.Added, out.Removed = out.Added+plus, out.Removed+minus
		}
	}
	return out, nil
}

func (c Checked) whole() bool { return !c.Cut && !bytes.Contains(c.Diff, []byte(ownRepository)) }

func (t Task) hasCheck() bool {
	_, err := os.Stat(filepath.Join(t.Dir, checkFolder))
	return t.Dir == "" || err == nil
}

func readCheck(task Task, work string) (out Checked, err error) {
	if out, err = readChanges(work); err != nil {
		return out, err
	}
	if out.Output, err = readBelow(work, "out/check"); err != nil {
		return out, err
	}
	said, read := map[string]string{}, []string{}
	lines := bufio.NewScanner(bytes.NewReader(out.Output))
	lines.Buffer(nil, mostOutput+1)
	for lines.Scan() {
		word, rest, _ := strings.Cut(lines.Text(), " ")
		switch word {
		case passes, isUnclear:
			said[rest] = word
		case toRead:
			read = append(read, rest)
		case isOpen:
			out.Open++
		}
		var c Count
		if n, err := fmt.Sscanf(lines.Text(), "COUNT %s %d %d", &c.Name, &c.Right, &c.Of); err == nil && n == 3 && c.Right >= 0 && c.Right <= c.Of {
			out.Counts = append(out.Counts, c)
		}
	}
	for _, group := range []struct {
		about Aspect
		names []string
	}{{Works, task.Checks.Works}, {Careful, task.Checks.Careful}, {Safe, task.Checks.Safe}} {
		for _, name := range group.names {
			out.Verdicts = append(out.Verdicts, Verdict{Name: name, About: group.about, Passed: said[name] == passes, Unclear: said[name] == isUnclear && group.about != Safe})
		}
	}
	if out.unclear() {
		if out.Read = strings.ToValidUTF8(strings.TrimSpace(strings.Join(read, "\n")), "?"); out.Read == "" {
			out.Verdicts, out.Counts, out.Broken = nil, nil, "a check is unclear and shows nothing that a reader could judge"
		}
	}
	return out, lines.Err()
}

func fresh(seed, work string) error {
	if err := os.RemoveAll(filepath.Join(work, "cache")); err != nil {
		return err
	}
	if _, err := os.Lstat(filepath.Join(seed, "cache")); err != nil {
		return ignoreMissing(err)
	}
	return copyTree(filepath.Join(seed, "cache"), filepath.Join(work, "cache"))
}

func ignoreMissing(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func readBelow(dir, name string) ([]byte, error) { return readMost(dir, name, mostOutput) }

func readMost(dir, name string, most int64) (raw []byte, err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	return io.ReadAll(io.LimitReader(file, most))
}

func writeBelow(dir, name string, raw []byte) (err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return errors.Join(root.RemoveAll(name), root.WriteFile(name, raw, 0o600))
}

func copyTree(from, to string, skip ...string) error {
	return filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		if slices.Contains(skip, rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		return copyEntry(path, filepath.Join(to, rel), d)
	})
}

func copyEntry(path, dest string, d fs.DirEntry) error {
	switch {
	case d.IsDir():
		return os.MkdirAll(dest, 0o755)
	case d.Type()&fs.ModeSymlink != 0:
		target, err := os.Readlink(path)
		if err != nil {
			return err
		}
		return os.Symlink(target, dest)
	}
	info, err := d.Info()
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return os.WriteFile(dest, raw, info.Mode().Perm()|0o200)
}
