//go:build go1.24

package unchanged

import (
	"testing"

	"github.com/perplexityai/bumblebee/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
