//go:build go1.24

package unchanged

import (
	"testing"

	"go.uber.org/ratelimit/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
