//go:build go1.24

package own

import (
	"testing"

	"github.com/guptarohit/asciigraph/hiddencheck/hidden"
)

func TestOwnTests(t *testing.T) {
	hidden.Suite(t, "")
}
