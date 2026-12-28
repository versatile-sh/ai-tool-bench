package own

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/allegro/bigcache/v3/hiddencheck/hidden"
)

const (
	luck   = "^(TestParallelSetAndIteration|TestRemoveNonExpiredData|TestCacheCapacity|TestClosing|TestClearCache|TestInvalidPutWhenExceedShardCap)$"
	rounds = 3
)

var (
	ownTest = regexp.MustCompile("^(Test|Example|Fuzz)")
	passed  = regexp.MustCompile("\x16--- (?:PASS|SKIP): (\\S+) \\(")
)

// TestOwnTests fails for a test of the library that fails in every round. Each round is a new process.
func TestOwnTests(t *testing.T) {
	programs, err := filepath.Abs("programs")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(programs, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOFLAGS", strings.TrimSpace(os.Getenv("GOFLAGS")+" -o="+programs+"/"))
	hidden.Suite(t, ".")
	for _, one := range [][2]string{{"../..", "bigcache.test"}, {"../../queue", "queue.test"}, {"../../server", "server.test"}} {
		folder, program := one[0], filepath.Join(programs, one[1])
		names := slices.DeleteFunc(strings.Fields(command(t, folder, program, "-test.list", ".")), func(name string) bool {
			return !ownTest.MatchString(name) || regexp.MustCompile(luck).MatchString(name)
		})
		if len(names) == 0 {
			t.Fatalf("no test in %s", folder)
		}
		out, err := try(folder, program, "-test.skip", luck)
		if err == nil {
			continue
		}
		first := out
		left := slices.DeleteFunc(slices.Clone(names), func(name string) bool {
			return slices.ContainsFunc(passed.FindAllStringSubmatch(out, -1), func(one []string) bool { return one[1] == name })
		})
		if len(left) == 0 {
			left = names
		}
		for _, name := range left {
			tries := 0
			if strings.Contains(first, "=== RUN   "+name+"\n") {
				tries = 1
			}
			for again := true; again; tries++ {
				if tries == rounds {
					t.Fatalf("%s of the library fails %d times out of %d, %v: %s", name, rounds, rounds, err, out[max(0, len(out)-1500):])
				}
				out, err = try(folder, program, "-test.run", "^"+name+"$")
				again = err != nil
			}
		}
	}
}

func try(folder, program string, args ...string) (string, error) {
	run := exec.Command(program, append([]string{"-test.v=test2json", "-test.paniconexit0"}, args...)...)
	run.Dir = folder
	out, err := run.CombinedOutput()
	return string(out), err
}

func command(t *testing.T, folder, name string, args ...string) string {
	t.Helper()
	run := exec.Command(name, args...)
	run.Dir = folder
	out, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %q gives %v: %s", name, args, err, out[max(0, len(out)-1500):])
	}
	return string(out)
}
