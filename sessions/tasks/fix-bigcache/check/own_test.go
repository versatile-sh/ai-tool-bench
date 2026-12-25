package own

import (
	"testing"

	"github.com/allegro/bigcache/v3/hiddencheck/hidden"
)

func TestOwnTests(t *testing.T) {
	hidden.Suite(t, "^(TestParallelSetAndIteration|TestRemoveNonExpiredData|TestCacheCapacity|TestClosing)$")
}
