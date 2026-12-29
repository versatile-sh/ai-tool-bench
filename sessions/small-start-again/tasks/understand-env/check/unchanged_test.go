//go:build go1.24

package unchanged

import (
	"testing"

	"github.com/caarlos0/env/v11/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
