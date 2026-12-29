//go:build go1.24

package own

import (
	"testing"

	"go.uber.org/ratelimit/hiddencheck/hidden"
)

func TestOwnTests(t *testing.T) {
	hidden.Suite(t, "")
}
