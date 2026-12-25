package own

import (
	"os"
	"testing"

	"github.com/yuin/goldmark/hiddencheck/hidden"
)

// TestOwnTests gives the tests of goldmark that measure time ten minutes instead of five seconds.
func TestOwnTests(t *testing.T) {
	t.Setenv("GOLDMARK_TEST_TIMEOUT_MULTIPLIER", "120")
	t.Setenv("GOFLAGS", os.Getenv("GOFLAGS")+" -count=1")
	hidden.Suite(t, "")
}
