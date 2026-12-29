//go:build go1.24

package unchanged

import (
	"testing"

	"github.com/unrolled/secure/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
