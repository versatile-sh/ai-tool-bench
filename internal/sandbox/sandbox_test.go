package sandbox

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if err := Prepare(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func TestAContainerGetsItsImageByItself(t *testing.T) {
	const look, get = "image inspect " + Image, "pull -q --platform " + platform + " " + Image
	for name, c := range map[string]struct {
		program string
		fine    bool
		want    []string
	}{
		"the image is there":     {"exit 0", true, []string{look, "run", "run"}},
		"the image is not there": {"[ $1 != image ]", true, []string{look, get, "run", "run"}},
		"nobody can get it":      {"echo no such host >&2; exit 1", false, []string{look, get, look, get}},
	} {
		t.Run(name, func(t *testing.T) {
			folder := t.TempDir()
			program := "#!/bin/sh\necho $1 $2 $3 $4 $5 >>" + folder + "/asked\n" + c.program + "\n"
			if err := os.WriteFile(filepath.Join(folder, "docker"), []byte(program), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", folder+":"+os.Getenv("PATH"))
			defer func(before bool) { ready.image = before }(ready.image)
			ready.image = false
			for range 2 {
				_, _, err := Box{}.Run(t.Context(), "true", "")
				if (err == nil) != c.fine || err != nil && !strings.Contains(err.Error(), "could not get the image: exit status 1: no such host") {
					t.Errorf("got %v", err)
				}
			}
			raw, err := os.ReadFile(filepath.Join(folder, "asked"))
			if err != nil {
				t.Fatal(err)
			}
			asked := strings.Split(strings.TrimSpace(string(raw)), "\n")
			if !slices.EqualFunc(asked, c.want, strings.HasPrefix) {
				t.Errorf("docker was asked for %q", asked)
			}
		})
	}
}

func box(t *testing.T) Box {
	t.Helper()
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "in.txt"), []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return Box{Case: folder}
}

func (b Box) must(t *testing.T, command string) (text string, code int) {
	t.Helper()
	text, code, err := b.Run(t.Context(), command, "")
	if err != nil {
		t.Fatal(err)
	}
	return text, code
}

func contains(t *testing.T, text string, wanted ...string) {
	t.Helper()
	for _, want := range wanted {
		if !strings.Contains(text, want) {
			t.Errorf("%q is missing from:\n%s", want, text)
		}
	}
}

func TestThereIsNoNetwork(t *testing.T) {
	t.Parallel()
	text, _ := box(t).must(t, `ls /sys/class/net; node -e "require('net').connect({port: 53, host: '192.0.2.1', timeout: 3000}).on('error', e => console.log(e.code)).on('timeout', () => process.exit())"; getent hosts github.com || echo no names`)
	if !strings.HasPrefix(text, "lo\nENETUNREACH") {
		t.Errorf("another network card is visible: %s", text)
	}
	contains(t, text, "no names")
}

func TestTheNetworkOpensOnlyOnRequest(t *testing.T) {
	t.Parallel()
	b := box(t)
	b.Network = true
	text, _ := b.must(t, "ls /sys/class/net")
	contains(t, text, "eth0")
}

func TestTheCaseAndTheInputsCannotBeChanged(t *testing.T) {
	t.Parallel()
	b := box(t)
	input := t.TempDir()
	if err := os.WriteFile(filepath.Join(input, "data"), []byte("pinned"), 0o644); err != nil {
		t.Fatal(err)
	}
	b.Inputs = map[string]string{"tool": input}
	for _, command := range []string{"echo changed > in.txt", "rm in.txt", "echo changed > /inputs/tool/data", "touch /inputs/tool/new"} {
		text, code := b.must(t, command)
		if code == 0 || !strings.Contains(text, "Read-only file system") {
			t.Errorf("%s was allowed: %d %s", command, code, text)
		}
	}
	if raw, _ := os.ReadFile(filepath.Join(b.Case, "in.txt")); string(raw) != "original\n" {
		t.Errorf("the host file is now %q", raw)
	}
}

func TestThePlacesOfAnInputAreNamed(t *testing.T) {
	t.Parallel()
	tool := t.TempDir()
	if err := os.WriteFile(filepath.Join(tool, "mine"), []byte("#!/bin/sh\necho found in $PWD, also $INPUT_TOOL\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	b := Box{Inputs: map[string]string{"tool": tool}, Path: []string{"/inputs/tool"}, Workdir: "/inputs/tool"}
	if text, _ := b.must(t, "mine"); text != "found in /inputs/tool, also /inputs/tool\n" {
		t.Errorf("got %q", text)
	}
}

func TestAFolderWithAStrangeNameIsMounted(t *testing.T) {
	t.Parallel()
	odd := filepath.Join(t.TempDir(), `a,b:c "d`)
	if err := os.Mkdir(odd, 0o755); err != nil {
		t.Fatal(err)
	}
	if text, code := (Box{Case: odd}).must(t, "ls -A /case"); text != "" || code != 0 {
		t.Errorf("got %q, %d", text, code)
	}
}

func TestAMissingFolderIsRefusedAndNotCreated(t *testing.T) {
	t.Parallel()
	missing := filepath.Join(t.TempDir(), "missing")
	if _, _, err := (Box{Case: missing}).Run(t.Context(), "true", ""); err == nil {
		t.Error("a folder that does not exist was accepted")
	}
	if _, err := os.Stat(missing); err == nil {
		t.Error("the folder was created on the host")
	}
}

func TestTheProgramsOfTheImageCannotBeChanged(t *testing.T) {
	t.Parallel()
	text, code := box(t).must(t, "touch /usr/bin/new")
	if code == 0 {
		t.Errorf("a program was added: %s", text)
	}
	mounts, _ := box(t).must(t, "grep ' / ' /proc/mounts")
	if !regexp.MustCompile(` / \w+ ro,`).MatchString(mounts) {
		t.Errorf("the image is writable: %s", mounts)
	}
}

func TestNothingSurvivesFromOneRunToTheNext(t *testing.T) {
	t.Parallel()
	b := box(t)
	if text, _ := b.must(t, "echo memory > ~/state && echo memory > /tmp/state && cat ~/state /tmp/state"); text != "memory\nmemory\n" {
		t.Errorf("the temporary folders are not writable: %s", text)
	}
	if text, _ := b.must(t, "ls -A ~ /tmp"); text != "/home/dev:\n\n/tmp:\n" {
		t.Errorf("something survived: %s", text)
	}
}

func TestNoVariableOfTheHostGetsIn(t *testing.T) {
	t.Setenv("SECRET_TOKEN", "leak")
	t.Setenv("LANG", "pt_BR.UTF-8")
	t.Setenv("TZ", "Asia/Tokyo")
	text, _ := box(t).must(t, "env; date +%Z")
	if strings.Contains(text, "leak") || strings.Contains(text, "pt_BR") || !strings.HasSuffix(text, "UTC\n") {
		t.Errorf("the host is visible: %s", text)
	}
}

func TestNoProxyOfTheDockerSettingsGetsIn(t *testing.T) {
	home := t.TempDir()
	settings := `{"proxies":{"default":{"httpProxy":"http://leak.invalid","httpsProxy":"http://leak.invalid","noProxy":"leak","ftpProxy":"leak","allProxy":"leak"}}}`
	if err := os.WriteFile(filepath.Join(home, "config.json"), []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOCKER_CONFIG", home)
	if text, _ := box(t).must(t, "env"); strings.Contains(text, "leak") {
		t.Errorf("a proxy of the host is visible: %s", text)
	}
}

func TestAPassedVariableNeverAppearsInTheCommandLine(t *testing.T) {
	t.Setenv("SECRET_TOKEN", "leak")
	b := Box{PassEnv: []string{"SECRET_TOKEN"}, Env: map[string]string{"PLAIN": "shown"}}
	args, err := b.args("name")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(args, " "), "leak") {
		t.Error("the value is in the command line")
	}
	if text, _ := b.must(t, "echo $SECRET_TOKEN $PLAIN"); text != "leak shown\n" {
		t.Errorf("got %q", text)
	}
	b.PassEnv = []string{"SECRET_TOKEN=leak"}
	if _, err := b.args("name"); err == nil || strings.Contains(err.Error(), "leak") {
		t.Errorf("a value was accepted or repeated: %v", err)
	}
}

func TestNoFolderOfTheHostIsVisible(t *testing.T) {
	t.Parallel()
	text, _ := box(t).must(t, "ls -A /home /home/dev /case; ls -A /inputs /work 2>/dev/null; hostname")
	if text != "/case:\nin.txt\n\n/home:\ndev\nnode\n\n/home/dev:\ndev\n" {
		t.Errorf("unexpected folders: %s", text)
	}
	if text, _ := box(t).must(t, "test -e /var/run/docker.sock || echo none"); text != "none\n" {
		t.Error("the container can talk to Docker")
	}
}

func TestTheProcessHasNoPrivileges(t *testing.T) {
	t.Parallel()
	text, _ := box(t).must(t, "grep -E 'Cap|NoNewPrivs' /proc/self/status")
	const none = "0000000000000000"
	want := []string{"CapInh:", none, "CapPrm:", none, "CapEff:", none, "CapBnd:", none, "CapAmb:", none, "NoNewPrivs:", "1"}
	if got := strings.Fields(text); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("got %v", got)
	}
}

func TestTheUserAndTheNumberOfProcessorsAreFixed(t *testing.T) {
	t.Parallel()
	if got, _, err := (Box{}).Run(t.Context(), "id -u; id -g; nproc", ""); err != nil || got != "1000\n1000\n2\n" {
		t.Errorf("got %q, %v", got, err)
	}
	for slot, want := range []string{"0,1", "2,3", "4,5", "0,1"} {
		if got := processors(slot, []string{"0", "1", "2", "3", "4", "5", "6"}); got[1] != want {
			t.Errorf("slot %d: got %s want %s", slot, got[1], want)
		}
	}
	if processors(0, []string{"0"}) != nil {
		t.Error("a computer with one processor was asked for two")
	}
}

func TestOnlyASessionCanWriteToTheHost(t *testing.T) {
	t.Parallel()
	work := t.TempDir()
	b := Box{Work: work, Workdir: "/work"}
	if text, code := b.must(t, "echo done > out.txt"); code != 0 {
		t.Fatalf("exit %d: %s", code, text)
	}
	if raw, _ := os.ReadFile(filepath.Join(work, "out.txt")); string(raw) != "done\n" {
		t.Errorf("got %q", raw)
	}
}

func TestTheSameJobInFourLanguagesGivesTheSameText(t *testing.T) {
	t.Parallel()
	for name, command := range map[string]string{
		"shell": "tr a-z A-Z < in.txt",
		"node":  `node -e "process.stdout.write(require('fs').readFileSync('in.txt','utf8').toUpperCase())"`,
		"perl":  "perl -pe '$_ = uc' in.txt",
		"awk":   "awk '{print toupper($0)}' in.txt",
	} {
		if text, code := box(t).must(t, command); text != "ORIGINAL\n" || code != 0 {
			t.Errorf("%s gave %q, %d", name, text, code)
		}
	}
}

func TestRelativeDatesDoNotDependOnToday(t *testing.T) {
	t.Parallel()
	when := fmt.Sprintf("'@%d +0000'", Now-3*86400)
	text, code := Box{}.must(t, "cd ~ && git init -q r && cd r && GIT_AUTHOR_DATE="+when+" GIT_COMMITTER_DATE="+when+
		" git -c user.name=a -c user.email=a@b commit -q --allow-empty -m x && git log --format=%ar")
	if text != "3 days ago\n" || code != 0 {
		t.Errorf("got %q, %d", text, code)
	}
}

func TestErrorsAndTheExitCodeAreKept(t *testing.T) {
	t.Parallel()
	text, code, err := Box{}.Run(t.Context(), "cat; echo problem >&2; exit 3", "given\n")
	if text != "given\nproblem\n" || code != 3 || err != nil {
		t.Errorf("got %q, %d, %v", text, code, err)
	}
}

func TestACommandThatNeverEndsIsStopped(t *testing.T) {
	t.Parallel()
	_, _, err := Box{Timeout: time.Second}.Run(t.Context(), "sleep 60", "")
	if err == nil || !strings.Contains(err.Error(), "took more than 1s") {
		t.Errorf("got %v", err)
	}
	if _, code, err := (Box{}).Run(t.Context(), "exit 124", ""); code != 124 || err != nil {
		t.Errorf("an ordinary exit code was taken for a timeout: %d, %v", code, err)
	}
}

func TestACancelledRunLeavesNothingBehind(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	began := time.Now()
	mark := "echo cancelled-" + rand.Text()
	_, err := Box{}.Stream(ctx, mark+"; sleep 60", func(time.Duration, []byte) { cancel() })
	if err == nil || time.Since(began) > 30*time.Second {
		t.Errorf("not cancelled: %v after %s", err, time.Since(began))
	}
	running, err := exec.CommandContext(t.Context(), "docker", "ps", "--no-trunc", "--format", "{{.Command}}").Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(running), mark) {
		t.Errorf("the container of %q is still there", mark)
	}
}

func TestLinesAreTimedFromTheStartOfTheCommand(t *testing.T) {
	t.Parallel()
	type seen struct {
		at, before time.Duration
		text       string
	}
	var got []seen
	began := time.Now()
	code, err := Box{}.Stream(t.Context(), "echo one; echo hidden >&2; sleep 2; printf two; exit 4", func(at time.Duration, raw []byte) {
		got = append(got, seen{at, time.Since(began) - at, string(raw)})
	})
	if err != nil || code != 4 || len(got) != 2 || got[0].text != "one" || got[1].text != "two" {
		t.Fatalf("got %v, %d, %v", got, code, err)
	}
	if got[0].at > time.Second || got[1].at < time.Second {
		t.Errorf("wrong times: %v", got)
	}
	if got[0].before < 50*time.Millisecond {
		t.Errorf("the start of the container counts as time of the command: %v", got)
	}
}

func TestTheLimitCountsEveryContainerOfTheProgram(t *testing.T) {
	Limit(2)
	defer Limit(4)
	work := t.TempDir()
	var most atomic.Int64
	b := Box{Work: work}
	const script = `own=/work/$(od -An -tx1 -N8 /dev/urandom | tr -d ' ').on; touch $own; n=$(ls /work | grep -c on); sleep 2; echo $n; rm -f $own`
	t.Run("group", func(t *testing.T) {
		for range 6 {
			t.Run("one", func(t *testing.T) {
				t.Parallel()
				var n int64
				text, _ := b.must(t, script)
				if _, err := fmt.Sscan(text, &n); err != nil {
					t.Error(err)
				}
				for old := most.Load(); n > old && !most.CompareAndSwap(old, n); old = most.Load() {
				}
			})
		}
	})
	if got := most.Load(); got > 2 {
		t.Errorf("%d containers ran at once", got)
	}
}

func TestPinnedContainersStayOnTheirProcessors(t *testing.T) {
	for _, wrong := range []string{"0,1; rm", "a,b", "0", "0,0", "0,100000", "-1,0"} {
		if Pin(wrong, 2) == nil {
			t.Errorf("%q was accepted", wrong)
		}
	}
	if err := Pin("1,0", 2); err != nil || !slices.Equal(pinned, []string{"1", "0"}) {
		t.Fatalf("%q %v", pinned, err)
	}
	pinned = []string{"0", "2", "1", "3"}
	some := []string{"3", "5"}
	got := []string{processors(0, some)[1], processors(1, some)[1], processors(2, some)[1]}
	if err := Pin("", 2); err != nil {
		t.Fatal(err)
	}
	if want := []string{"0,2", "1,3", "0,2"}; !slices.Equal(got, want) || processors(0, some)[1] != "3,5" {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTheLimitLeavesNoPlaceWhileTwoContainersRun(t *testing.T) {
	Limit(2)
	defer Limit(4)
	work := t.TempDir()
	b := Box{Work: work}
	done := make(chan error, 2)
	for _, name := range []string{"one", "two"} {
		go func() {
			_, _, err := b.Run(t.Context(), "touch /work/"+name+".on; until [ -e /work/leave ]; do sleep 0.1; done", "")
			done <- err
		}()
	}
	for running := 0; running < 2; time.Sleep(10 * time.Millisecond) {
		select {
		case err := <-done:
			t.Fatalf("a container ended before it was told to: %v", err)
		default:
		}
		here, _ := filepath.Glob(filepath.Join(work, "*.on"))
		running = len(here)
	}
	if free := len(slots); free != 0 {
		t.Errorf("%d more containers may start while two run", free)
	}
	if err := os.WriteFile(filepath.Join(work, "leave"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	if free := len(slots); free != 2 {
		t.Errorf("%d places are free after both containers ended, want 2", free)
	}
}
