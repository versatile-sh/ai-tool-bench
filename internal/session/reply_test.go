package session

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestAHiddenCheckReadsTheFreeAnswerInBothLanguages(t *testing.T) {
	t.Parallel()
	p := sessionPlan(t, "plan.toml")
	for name, check := range map[string]struct{ file, text string }{
		"JavaScript": {"check.mjs", "import { says } from '/inputs/lib/helpers.mjs'\nexport const paid = () => says('4\\\\s*0\\\\s*5', 'not allowed')\n"},
		"Go": {"facts_test.go", `package facts

import (
	"testing"

	"github.com/go-chi/chi/v5/hiddencheck/hidden"
)

func TestPaid(t *testing.T) {
	hidden.Says(t, "4\\s*0\\s*5", "not allowed")
}
`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			for file, text := range map[string]string{
				filepath.Join("check", check.file): check.text, replyFile: "You get a 405,\n**Not Allowed**.", "wrong-reply.txt": "You get a 404, which is not allowed.",
			} {
				path := filepath.Join(dir, file)
				if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(text), 0o600)); err != nil {
					t.Fatal(err)
				}
			}
			task := Task{ID: "free", Repo: "chi", Dir: dir, Checks: Checks{Works: []string{"paid"}}}
			for file, want := range map[string]bool{replyFile: true, "wrong-reply.txt": false} {
				if got := checkAfter(t, p, task, file); got.Correct() != want {
					t.Errorf("%s: %+v\n%s", file, got.Verdicts, got.Output)
				}
			}
		})
	}
}
