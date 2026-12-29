//go:build go1.24

package unchanged

import (
	"testing"

	"github.com/looplab/fsm/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
