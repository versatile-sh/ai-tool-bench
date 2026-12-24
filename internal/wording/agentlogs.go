package wording

import (
	"crypto/sha256"
	"slices"
	"strings"
)

// Task is one task that somebody gave to a cloud agent of GitHub, with the fields that AgentLogs has for it.
type Task struct{ Session, Event, Login, Account, ID, Prompt string }

// Fields are the names of these fields in the files of AgentLogs, in the same order.
var Fields = []string{"session_index", "event.type", "user.login", "user.type", "task.id", "prompt"}

var boxes = []string{
	"repo_agents", "agents_page", "agents_panel", "immersive_page", "activity_panel", "dashboard", "new_agent_task_button",
	"android_mobile_repo_profile", "ios_mobile_repo_profile", "github_app_mobile",
}

const (
	sameText = 3
	button   = "Fix the failing GitHub Actions"
)

func (t Task) typed() bool {
	in := func(box string) bool { return strings.HasPrefix(t.Event, box) }
	return t.Session == "0" && t.Prompt != "" && t.Login != "" && slices.ContainsFunc(boxes, in)
}

func (t Task) program() bool {
	return !strings.EqualFold(t.Account, "user") || strings.HasSuffix(t.Login, "[bot]") || strings.HasSuffix(strings.ToLower(t.Login), "-bot")
}

// OnePerPerson draws one request of each person, always the same one, and says how many requests people had typed.
func OnePerPerson(tasks []Task) (requests []string, typed int) {
	senders := map[string]map[string]bool{}
	for _, t := range tasks {
		if !t.typed() {
			continue
		}
		typed++
		text := strings.TrimSpace(t.Prompt)
		if senders[text] == nil {
			senders[text] = map[string]bool{}
		}
		senders[text][t.Login] = true
	}
	type drawn struct{ order, prompt string }
	best := map[string]drawn{}
	for _, t := range tasks {
		if !t.typed() || t.program() || len(senders[strings.TrimSpace(t.Prompt)]) >= sameText || strings.HasPrefix(t.Prompt, button) {
			continue
		}
		sum := sha256.Sum256([]byte("ai-tool-bench" + t.Login + t.ID))
		if had, ok := best[t.Login]; !ok || string(sum[:]) < had.order {
			best[t.Login] = drawn{string(sum[:]), t.Prompt}
		}
	}
	all := make([]drawn, 0, len(best))
	for _, d := range best {
		all = append(all, d)
	}
	slices.SortFunc(all, func(a, b drawn) int { return strings.Compare(a.order, b.order) })
	for _, d := range all {
		requests = append(requests, d.prompt)
	}
	return requests, typed
}
