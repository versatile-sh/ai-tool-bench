package unchanged

import (
	"testing"

	"github.com/go-chi/chi/v5/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
