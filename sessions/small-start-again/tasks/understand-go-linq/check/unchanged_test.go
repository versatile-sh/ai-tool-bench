//go:build go1.24

package unchanged

import (
	"testing"

	"github.com/ahmetb/go-linq/v5/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
