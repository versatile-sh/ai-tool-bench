package report

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	shownLines      = 12
	shownCharacters = 1000
)

func (p *page) promises(r result.Result, evidence map[string]string) {
	if len(r.Promises) == 0 {
		return
	}
	p.paragraph("## What the project promises, checked command by command")
	rows := make([][]string, len(r.Promises))
	for i, one := range r.Promises {
		kept := "not asked: no command is about it"
		if one.Total > 0 {
			kept = score(one.Count)
		}
		broken := make([]string, len(one.Broken))
		for n, id := range one.Broken {
			broken[n] = "`" + id + "`"
		}
		rows[i] = []string{one.Name, one.Arm, fmt.Sprintf("“%s” ([source](%s))", cell(one.Words), one.Where), "**" + kept + "**", strings.Join(broken, ", ")}
	}
	p.WriteString(table([]string{"Promise", "Side", "In the words of the project", "Kept", "Broken by"}, rows) + "\n")
	p.paragraph("Nothing was sampled here: every command was counted, so one that breaks a promise is enough. " +
		"A command that the tool left as it was does not count.")
	p.exceptions(r)
	p.breaches(r, evidence)
	p.leftOut(r)
}

func (p *page) exceptions(r result.Result) {
	var lines []string
	for _, one := range r.Promises {
		for _, id := range slices.Sorted(maps.Keys(one.Except)) {
			lines = append(lines, fmt.Sprintf("`%s` about “%s”: %s", id, one.Name, strings.TrimSuffix(one.Except[id], ".")))
		}
	}
	if len(lines) > 0 {
		p.list("Not asked", lines)
	}
}

func (p *page) breaches(r result.Result, evidence map[string]string) {
	for _, i := range r.Items {
		var broken []result.Promised
		for _, one := range r.Promises {
			if kept, asked := i.Promises.Get(one.Name); asked && !kept {
				broken = append(broken, one)
			}
		}
		if len(broken) == 0 {
			continue
		}
		arms := []string{original(r.Standings)}
		reasons := make([]string, len(broken))
		for n, one := range broken {
			reasons[n] = one.Name + ": " + breach(r, i, one, evidence)
			if !slices.Contains(arms, one.Arm) {
				arms = append(arms, one.Arm)
			}
		}
		command, _ := i.Commands.Get(arms[0])
		p.paragraph("**`%s`** <code>%s</code>", i.ID, cell(command))
		p.paragraph("- %s", strings.Join(reasons, "\n- "))
		p.WriteString("<details><summary>The outputs</summary>\n\n")
		for _, arm := range arms {
			if texts, _ := i.Texts.Get(arm); len(texts) > 0 {
				p.output(r.ID, arm, texts[0], evidence)
			}
		}
		p.WriteString("</details>\n\n")
	}
}

func (p *page) output(id, arm string, t result.Text, evidence map[string]string) {
	if t.Withheld != "" {
		p.paragraph("%s, %s characters. %s", arm, count(t.Characters), withheld(id, t))
		return
	}
	p.paragraph("%s, [%s characters](evidence/%s/%s):", arm, count(t.Characters), id, t.File)
	p.paragraph("%s", code(beginning(evidence[t.File])))
}

func breach(r result.Result, i result.Item, one result.Promised, evidence map[string]string) string {
	base := original(r.Standings)
	switch one.Check {
	case "exit-code":
		before, _ := i.ExitCodes.Get(base)
		after, _ := i.ExitCodes.Get(one.Arm)
		return fmt.Sprintf("the original ends with %d, with %s it ends with %d", before, one.Arm, after)
	case "not-longer":
		return fmt.Sprintf("the output has %s bytes, and the original has %s", size(i, one.Arm, evidence), size(i, base, evidence))
	case "announced":
		return "information is missing, and the output does not say where the full version is"
	case "brought-back":
		return "the command in the note does not show everything that is missing" + returned(r, i, one)
	case "identical":
		return "the full version is not the original" + returned(r, i, one)
	default:
		var lost []string
		for _, kind := range one.Kinds {
			counts, has := i.FactsByKind.Get(kind)
			kept, _ := counts.Get(one.Arm)
			wanted, _ := counts.Get("wanted")
			if has && kept < wanted {
				lost = append(lost, fmt.Sprintf("%s %s", kind, score(result.Count{Passed: kept, Total: wanted})))
			}
		}
		return "not everything is there: " + strings.Join(lost, ", ")
	}
}

func size(i result.Item, arm string, evidence map[string]string) string {
	texts, _ := i.Texts.Get(arm)
	if len(texts) == 0 {
		return noData
	}
	if texts[0].Withheld != "" {
		values, _ := i.Metrics.Get("bytes")
		if bytes, _ := values.Get(arm); bytes != nil {
			return number(*bytes)
		}
		return noData
	}
	return count(len(evidence[texts[0].File]))
}

func returned(r result.Result, i result.Item, one result.Promised) string {
	text, asked := i.Returned.Get(one.Name)
	if !asked {
		return ""
	}
	if text.Withheld != "" {
		return " (what it prints " + text.Withheld + ", so it is not published)"
	}
	return fmt.Sprintf(" ([what it prints](evidence/%s/%s))", r.ID, text.File)
}

func (p *page) leftOut(r result.Result) {
	var lines []string
	for _, i := range r.Items {
		values, _ := i.Metrics.Get(r.MetricSpecs[0].Name)
		for _, e := range values {
			if e.Value != nil && *e.Value > 0 {
				continue
			}
			code, _ := i.ExitCodes.Get(e.Key)
			reason := "prints nothing"
			if e.Value == nil {
				reason = fmt.Sprintf("ends with %d where the original works", code)
			}
			lines = append(lines, fmt.Sprintf("`%s`: %s %s", i.ID, e.Key, reason))
		}
	}
	if len(lines) > 0 {
		p.list("Left out of every saving on this page", lines)
	}
}

func beginning(text string) string {
	if strings.TrimSpace(text) == "" {
		return "(nothing)"
	}
	lines := strings.SplitAfter(text, "\n")
	short := strings.Join(lines[:min(len(lines), shownLines)], "")
	if utf8.RuneCountInString(short) > shownCharacters {
		short = string([]rune(short)[:shownCharacters])
	}
	if len(short) < len(text) {
		short = strings.TrimRight(short, "\n") + "\n(and so on)"
	}
	return short
}
