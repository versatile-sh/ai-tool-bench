//go:build go1.24

package unchanged

import (
	"testing"

	"github.com/d5/tengo/v2/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
