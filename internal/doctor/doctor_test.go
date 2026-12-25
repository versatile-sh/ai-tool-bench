package doctor

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

func fit() Host {
	return Host{
		OS: "linux", Arch: "amd64", Processors: 8, Cache: "/downloads", Licence: "LICENCE", Key: "KEY", Sides: 3,
		Lookup: func(string) (string, bool) { return "", false },
		Run: func(_ context.Context, name string, args ...string) (string, error) {
			switch {
			case name == "git":
				return "git version 2.50.1\n", nil
			case args[0] == "version":
				return "29.1.0\n", nil
			default:
				return "8 linux\n", nil
			}
		},
		Memory:    func() (int64, error) { return 32 * gigabyte, nil },
		Room:      func(string) (int64, error) { return 100 * gigabyte, nil },
		Answers:   func(context.Context, string) error { return nil },
		Container: func(context.Context, string, bool) error { return nil },
		Load: func(context.Context) (session.Computer, error) {
			return session.Computer{BusyPct: 3, LimitPct: 10}, nil
		},
	}
}

func says(name, out string, err error) func(context.Context, string, ...string) (string, error) {
	usual := fit().Run
	return func(ctx context.Context, program string, args ...string) (string, error) {
		if strings.HasPrefix(name, program) && strings.HasSuffix(name, args[0]) {
			return out, err
		}
		return usual(ctx, program, args...)
	}
}

func all(t *testing.T, h Host) []Finding {
	t.Helper()
	tests, recordings := h.Look(t.Context(), true)
	return append(tests, recordings...)
}

func find(t *testing.T, found []Finding, name string) Finding {
	t.Helper()
	at := slices.IndexFunc(found, func(f Finding) bool { return f.Name == name })
	if at < 0 {
		t.Fatalf("nothing was said about %s in %+v", name, found)
	}
	return found[at]
}

func TestAFitComputerHasNothingToRepair(t *testing.T) {
	h := fit()
	h.Lookup = func(name string) (string, bool) { return "a-long-secret-value", name == "LICENCE" }
	h.Missing = []string{"example.org"}
	found := all(t, h)
	for _, f := range found {
		if f.State != Fine || f.Repair != "" {
			t.Errorf("%s: %s: %s, repair: %s", f.Name, f.State, f.Says, f.Repair)
		}
	}
	names := []string{}
	for _, f := range found {
		names = append(names, f.Name)
	}
	if got := strings.Join(names, " "); got != "system processors memory disk git docker network container workspace waiting time load sides sign-in" {
		t.Errorf("looked at %s", got)
	}
}

func TestEachFaultIsFoundAndHasItsRepair(t *testing.T) {
	broken := errors.New("exit status 1")
	for _, c := range []struct {
		what, name string
		state      State
		repair     string
		change     func(*Host)
	}{
		{"another processor", "system", Note, "use Linux on x86-64", func(h *Host) { h.OS, h.Arch = "darwin", "arm64" }},
		{"one processor", "processors", Fault, "two processors", func(h *Host) { h.Processors = 1 }},
		{"little memory", "memory", Note, "--jobs 2", func(h *Host) { h.Memory = func() (int64, error) { return 5 * gigabyte, nil } }},
		{"no memory", "memory", Note, "--jobs 1", func(h *Host) { h.Memory = func() (int64, error) { return gigabyte, nil } }},
		{"unknown memory", "memory", Note, "give Docker", func(h *Host) { h.Memory = func() (int64, error) { return 0, broken } }},
		{"no room for one test", "disk", Fault, "--cache", func(h *Host) {
			h.Needs, h.Room = inputs.Need{Together: 9, Largest: 6}, func(string) (int64, error) { return 5, nil }
		}},
		{"room for each test alone", "disk", Note, "--cache", func(h *Host) {
			h.Needs, h.Room = inputs.Need{Together: 9, Largest: 6}, func(string) (int64, error) { return 8, nil }
		}},
		{"an unknown disk", "disk", Note, "up to 7.4 GB", func(h *Host) {
			h.Needs, h.Room = inputs.Need{Together: 7_310_000_000}, func(string) (int64, error) { return 0, broken }
		}},
		{"no git", "git", Fault, "install git", func(h *Host) { h.Run = says("git --version", "", exec.ErrNotFound) }},
		{"no docker", "docker", Fault, "docs.docker.com/engine/install/", func(h *Host) { h.Run = says("docker version", "", exec.ErrNotFound) }},
		{"docker without permission", "docker", Fault, "usermod -aG docker", func(h *Host) {
			h.Run = says("docker version", "permission denied while trying to connect to the Docker daemon socket", broken)
		}},
		{"docker that does not run", "docker", Fault, "systemctl start docker", func(h *Host) {
			h.Run = says("docker version", "Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?", broken)
		}},
		{"docker with another trouble", "docker", Fault, "docker version", func(h *Host) { h.Run = says("docker version", "client is too old", broken) }},
		{"docker for windows", "docker", Fault, "Linux containers", func(h *Host) { h.Run = says("docker info", "8 windows", nil) }},
		{"docker with few processors", "docker", Note, "--jobs 2", func(h *Host) { h.Run = says("docker info", "4 linux", nil) }},
		{"docker that says nothing", "docker", Note, "docker info", func(h *Host) { h.Run = says("docker info", "", broken) }},
		{"no network", "network", Fault, "HTTPS_PROXY", func(h *Host) {
			h.Missing, h.Answers = []string{"example.org"}, func(context.Context, string) error { return broken }
		}},
		{"no container", "container", Fault, "/downloads", func(h *Host) {
			h.Container = func(context.Context, string, bool) error { return broken }
		}},
		{"a workspace that nobody can write", "workspace", Fault, "rootless", func(h *Host) {
			h.Container = func(_ context.Context, _ string, write bool) error { return map[bool]error{true: broken}[write] }
		}},
		{"no figures of the load", "waiting time", Fault, "another computer", func(h *Host) {
			h.Load = func(context.Context) (session.Computer, error) { return session.Computer{}, broken }
		}},
		{"a busy computer", "load", Note, "wait a minute", func(h *Host) {
			h.Load = func(context.Context) (session.Computer, error) {
				return session.Computer{BusyPct: 40, LimitPct: 10}, nil
			}
		}},
		{"half a core for each session", "sides", Note, "--processors-each 1", func(h *Host) { h.Sides = 5 }},
		{"more sessions than processors", "sides", Note, "prices and answers still count", func(h *Host) { h.Sides = 9 }},
		{"no sign-in", "sign-in", Note, "claude setup-token", func(*Host) {}},
		{"a sign-in in two lines", "sign-in", Fault, "in one line", func(h *Host) {
			h.Lookup = func(string) (string, bool) { return "half-a-secret\nother-half", true }
		}},
	} {
		h := fit()
		c.change(&h)
		got := find(t, all(t, h), c.name)
		if got.State != c.state || !strings.Contains(got.Repair, c.repair) || got.Says == "" {
			t.Errorf("%s: got %+v", c.what, got)
		}
		if strings.Contains(got.Says+got.Repair, "half-a-secret") {
			t.Errorf("%s: the value of a secret is shown: %+v", c.what, got)
		}
	}
}

func TestTheDiskIsComparedWithWhatIsMissing(t *testing.T) {
	const gb = 1_000_000_000
	for _, c := range []struct {
		free  int64
		needs inputs.Need
		state State
		says  string
	}{
		{100 * gb, inputs.Need{}, Fine, "100.0 GB free, and every download is there"},
		{100 * gb, inputs.Need{Together: 9 * gb, Largest: 5 * gb}, Fine, "100.0 GB free, and the missing downloads take up to 9.0 GB"},
		{100 * gb, inputs.Need{Together: 1, Largest: 1}, Fine, "100.0 GB free, and the missing downloads take up to 0.1 GB"},
		{8 * gb, inputs.Need{Together: 9 * gb, Largest: 5 * gb}, Note, "8.0 GB free, and the missing downloads take up to 9.0 GB together; each test alone has room"},
		{4 * gb, inputs.Need{Together: 9 * gb, Largest: 5 * gb}, Fault, "4.0 GB free, and the missing downloads of one test alone take up to 5.0 GB"},
		{4 * gb, inputs.Need{Unmeasured: []string{"a", "b"}}, Fine, "4.0 GB free, and some downloads are missing; nobody has measured how much these take: a, b"},
	} {
		h := fit()
		h.Needs, h.Room = c.needs, func(string) (int64, error) { return c.free, nil }
		if got := h.disk(); got.State != c.state || got.Says != c.says || (got.Repair == "") != (c.state == Fine) {
			t.Errorf("%+v: got %+v", c.needs, got)
		}
	}
}

func TestNoContainerStartsWithoutDocker(t *testing.T) {
	h := fit()
	h.Run = says("docker version", "", exec.ErrNotFound)
	h.Container = func(context.Context, string, bool) error { t.Error("a container was started"); return nil }
	if found := all(t, h); Count(found, Fault) != 1 {
		t.Errorf("got %+v", found)
	}
}

func TestARecordingIsOnlyLookedAtWhenAsked(t *testing.T) {
	if _, recordings := fit().Look(t.Context(), false); len(recordings) > 0 {
		t.Errorf("got %+v", recordings)
	}
}

func TestTheAnswerNamesEachRepair(t *testing.T) {
	out := &strings.Builder{}
	Print(out, "Here:", []Finding{{"git", Fine, "2.50.1", ""}, {"docker", Fault, "it is not installed", "install it"}})
	want := "Here:\n\n  ok     git           2.50.1\n  fault  docker        it is not installed\n                       repair: install it\n\n"
	if out.String() != want {
		t.Errorf("got\n%s", out)
	}
}

func TestMemoryIsWhatProgramsCanStillUse(t *testing.T) {
	got, err := available(strings.NewReader("MemTotal: 9 kB\nMemFree: 1 kB\nMemAvailable:       4 kB\n"))
	if err != nil || got != 4096 {
		t.Errorf("got %d, %v", got, err)
	}
	if _, err := available(strings.NewReader("MemTotal: 9 kB\n")); err == nil {
		t.Error("a missing number was accepted")
	}
}

func TestRoomOfAFolderThatIsNotThereYet(t *testing.T) {
	if got, err := room(t.TempDir() + "/not/yet"); err != nil || got <= 0 {
		t.Errorf("got %d, %v", got, err)
	}
}

func TestThisComputerIsLookedAt(t *testing.T) {
	if testing.Short() {
		t.Skip("needs docker")
	}
	h := OnThisComputer()
	h.Cache = t.TempDir()
	for _, write := range []bool{false, true} {
		if err := h.Container(t.Context(), h.Cache, write); err != nil {
			t.Errorf("write %t: %v", write, err)
		}
	}
	if left, err := os.ReadDir(h.Cache); err != nil || len(left) > 0 {
		t.Errorf("left %v, %v", left, err)
	}
	if err := h.Container(t.Context(), h.Cache+"/gone", false); err == nil {
		t.Error("a folder that is not there was read")
	}
}
