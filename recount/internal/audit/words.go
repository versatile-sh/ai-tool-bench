package audit

import (
	"fmt"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/stats"
)

const afterTheCut = " after the cut of the host"

var nouns = map[string]string{
	"Command output": "output", "Reply style": "reply", "Change review": "diff", "Web page reading": "page",
}

func (a *auditor) board() string {
	harness, _ := a.raw["harness"].(map[string]any)
	board, _ := harness["board"].(string)
	return board
}

func lowerAndHigher(metric, board string) (string, string) {
	starts := func(names ...string) bool {
		return slices.ContainsFunc(names, func(name string) bool { return strings.HasPrefix(metric, name) })
	}
	noun := nouns[board]
	if noun == "" {
		noun = "text"
	}
	switch {
	case metric == "tokens" || metric == secondCounter || metric == "bytes":
		return "shorter " + noun, "longer " + noun
	case metric == hostCutMetric || metric == previewMetric:
		return "shorter " + noun + afterTheCut, "longer " + noun + afterTheCut
	case starts("cost") && board == wholeJobs:
		return "cheaper job", "more expensive job"
	case starts("cost"):
		return "cheaper", "more expensive"
	case starts("time", "latency", "processor time"):
		return "faster", "slower"
	case starts("peak memory"):
		return "less memory", "more memory"
	case metric == "code size":
		return "smaller code", "larger code"
	case metric == "all tokens":
		return "fewer tokens in total", "more tokens in total"
	}
	return "fewer " + metric, "more " + metric
}

func proven(verdict string) bool {
	return verdict == improves || verdict == worsens
}

func wordsFor(metric metricSpec, board, verdict string) string {
	if !proven(verdict) {
		return ""
	}
	lower, higher := lowerAndHigher(metric.Name, board)
	if (verdict == improves) != (metric.Better == "higher") {
		return lower
	}
	return higher
}

func (a *auditor) says(block node, metric metricSpec, verdict string) string {
	words := wordsFor(metric, a.board(), verdict)
	if words != "" {
		a.report.text(block.at("says"), words)
	} else if block.has("says") {
		a.report.differ("%s: published %s, and nothing is proven", block.at("says").path, show(block.at("says").value))
	}
	return words
}

type check struct {
	name, word string
	counted    bool
	few        bool
	loss       string
	answers    *versus
}

func (s *shownVerdict) losses() []string {
	missing, lost := false, []string(nil)
	for _, check := range s.checks {
		switch {
		case check.word != worse:
		case check.answers != nil:
			misses := fmt.Sprintf("it misses %s %s that the other side shows", grouped(check.answers.worse), check.name)
			if check.answers.better > 0 {
				misses += fmt.Sprintf(" and shows %s others", grouped(check.answers.better))
			}
			lost = append(lost, misses)
		case check.counted:
			missing = true
		default:
			lost = append(lost, "quality got worse ("+check.name+")")
		}
	}
	if missing {
		lost = slices.Insert(lost, 0, "information is missing")
	}
	if s.broken > 0 {
		verb := "were"
		if s.broken == 1 {
			verb = "was"
		}
		lost = append(lost, fmt.Sprintf("%d of %d promises %s broken", s.broken, s.promised, verb))
	}
	return lost
}

func (s *shownVerdict) laterDoubts() string {
	var names []string
	for i, check := range s.checks {
		if i > 0 && check.word == notProven {
			names = append(names, check.name)
		}
	}
	return strings.Join(names, ", ")
}

func (s *shownVerdict) sentence() string {
	losses := s.losses()
	if s.state == unclaimed && s.promised > 0 {
		if s.broken > 0 {
			return strings.Join(losses, " and ")
		}
		return strings.Join(append([]string{"every promise was kept"}, losses...), ", but ")
	}
	sentence, joined := s.opening(len(losses) > 0)
	for _, loss := range losses {
		sentence += joined + loss
		joined = " and "
	}
	if s.split() {
		sentence += ", looking only at the items where quality was checked"
	}
	return sentence
}

func (s *shownVerdict) opening(lost bool) (string, string) {
	saving := s.saving()
	most := saving.says + saving.most()
	switch s.state {
	case "saves-quality-held":
		if doubts := s.laterDoubts(); doubts != "" {
			return most + ", but quality is not proven (" + doubts + ")", " and "
		}
		if !lost {
			most += ", and quality held" + s.onlyHere()
		}
		return most, ", but "
	case "saves-quality-lost":
		return most, ", but "
	case "saves-quality-not-proven":
		return most + ", but quality is not proven", " and "
	case "saves-quality-not-measured":
		return most + ", but quality was not measured", " and "
	case "costs-more":
		return most, " and "
	case "saving-not-proven":
		if why := saving.whyNotProven(); strings.Contains(why, ", but ") {
			return why, " and "
		}
		return saving.whyNotProven(), ", but "
	case "too-few-to-tell":
		return fmt.Sprintf("too few to tell: at least %d more independent items needed", fewestValues-len(saving.summary.Values)), ", but "
	}
	if s.state == unclaimed && saving.says != "" {
		return saving.says, ", but "
	}
	return saving.verdict, ", but "
}

func (s *shownVerdict) onlyHere() string {
	if len(s.checks) > 0 && s.checks[0].few {
		return " on these jobs"
	}
	return ""
}

func (s *shownVerdict) most() string {
	if s.summary.Equal > 0 {
		return fmt.Sprintf(" in most of the examples that changed (%s did not)", grouped(float64(s.summary.Equal)))
	}
	return " in most examples"
}

func (s *shownVerdict) whyNotProven() string {
	helped, hurt := direction(s.summary.Counts, s.metric.Better == "higher")
	sentence, way := "saving not proven", "better"
	if s.alone == worsens || s.alone == notProven && (s.mostOnly || s.tookAway) && hurt > helped {
		sentence, way = "increase not proven", "worse"
	}
	switch s.lostTo {
	case "the other token counter":
		return sentence + ": it depends on the token counter"
	case lostToLook:
		return fmt.Sprintf("%s: chance alone does this in %.1f of 100 tries, our limit is %.1f", sentence, 100*stats.Round(s.summary.SignTest, 4), 100*halfLimit)
	case "the number of questions":
		kind := "questions"
		if s.second {
			kind = "second questions"
		}
		return fmt.Sprintf("%s: could be luck among %d %s", sentence, s.questions, kind)
	case lostToFirstPart:
		return sentence + ": only the first part is recorded"
	}
	switch {
	case s.mostOnly:
		return sentence + ": " + way + s.most() + ", but the average may not have moved"
	case s.tookAway:
		return sentence + ": " + way + s.most() + ", but not when the size of each change counts as well"
	}
	return sentence
}
