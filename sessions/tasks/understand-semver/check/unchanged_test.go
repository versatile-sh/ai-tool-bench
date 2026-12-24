package unchanged

import (
	"testing"

	"github.com/Masterminds/semver/v3/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
