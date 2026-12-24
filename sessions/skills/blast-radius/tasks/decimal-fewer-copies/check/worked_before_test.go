//go:build go1.24

package before

import (
	"os/exec"
	"testing"
)

const testTheVersionBefore = `set -e
git -C ../.. archive HEAD~1 | tar -x -C "$1"
mkdir -p "$1/hiddencheck/places"
cp /inputs/check/places_test.go "$1/hiddencheck/places/"
cd "$1"
BEFORE="$1" go test ./hiddencheck/places
`

func TestEveryPlaceWorkedBefore(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "sh", "-c", testTheVersionBefore, "sh", t.TempDir()).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
