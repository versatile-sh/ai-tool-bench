package unchanged

import (
	"testing"

	"github.com/golang-jwt/jwt/v5/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
