//go:build go1.24

package own

import (
	"testing"

	"github.com/ahmetb/go-linq/v5/hiddencheck/hidden"
)

func TestOwnTests(t *testing.T) {
	hidden.Suite(t, "")
}
