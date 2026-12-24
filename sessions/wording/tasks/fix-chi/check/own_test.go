package own

import (
	"testing"

	"github.com/go-chi/chi/v5/hiddencheck/hidden"
)

func TestOwnTests(t *testing.T) {
	hidden.Suite(t, "^TestThrottle")
}
