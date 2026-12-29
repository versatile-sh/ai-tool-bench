//go:build go1.24

package unchanged

import (
	"testing"

	"github.com/montanaflynn/stats/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
