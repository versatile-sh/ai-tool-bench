//go:build go1.24

package unchanged

import (
	"testing"

	"github.com/alitto/pond/v2/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
