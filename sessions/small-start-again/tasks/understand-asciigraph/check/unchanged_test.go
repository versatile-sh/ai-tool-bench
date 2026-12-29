//go:build go1.24

package unchanged

import (
	"testing"

	"github.com/guptarohit/asciigraph/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
