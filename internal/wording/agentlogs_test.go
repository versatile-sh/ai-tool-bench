package wording

import (
	"slices"
	"testing"
)

func TestOneRequestIsDrawnForEachPerson(t *testing.T) {
	typed := func(login, id, prompt string) Task { return Task{"0", "agents_page_new", login, "User", id, prompt} }
	bot, later, issue, app := typed("helper-Bot", "1", "bump it"), typed("ada", "2", "and now?"), typed("ada", "3", "see the issue"), typed("robot", "4", "do it")
	later.Session, issue.Event, app.Account = "1", "issue_assigned", "Bot"
	tasks := []Task{
		typed("ada", "5", "fix the login"), typed("ada", "6", "add a flag"), typed("ada", "7", "why is it slow"),
		typed("ben", "8", "Fix the failing GitHub Actions workflow"),
		typed("cem", "9", "hello"), typed("dia", "10", "hello"), typed("eve", "11", "hello "), typed("eve", "12", "rename it"),
		bot, later, issue, app,
	}
	got, count := OnePerPerson(tasks)
	if count != 10 || len(got) != 2 || !slices.Contains(got, "rename it") || slices.Contains(got, "hello") {
		t.Errorf("%d typed, drawn %q", count, got)
	}
	slices.Reverse(tasks)
	if again, _ := OnePerPerson(tasks); !slices.Equal(got, again) {
		t.Errorf("another order of the files draws %q, not %q", again, got)
	}
}
