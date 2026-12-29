//go:build go1.24

package unchanged

import (
	"testing"

	"dario.cat/mergo/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
