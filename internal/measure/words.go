package measure

import "strings"

var nouns = map[string]string{
	"Command output": "output", "Reply style": "reply", "Change review": "diff", "Web page reading": "page", "Calibration": "text",
}

// Words says in plain words what a lower and a higher value of a metric mean on a board, such as a shorter output.
func Words(board, metric string) (lower, higher string) {
	noun := nouns[board]
	if noun == "" {
		noun = "text"
	}
	switch {
	case strings.HasPrefix(metric, "cost") && board == "Whole jobs":
		return "cheaper job", "more expensive job"
	case strings.HasPrefix(metric, "cost"):
		return "cheaper", "more expensive"
	case strings.HasPrefix(metric, "time"), strings.HasPrefix(metric, "latency"), strings.HasPrefix(metric, "processor time"):
		return "faster", "slower"
	case strings.HasPrefix(metric, "peak memory"):
		return "less memory", "more memory"
	case metric == "tokens", metric == "tokens_cl100k", metric == "bytes":
		return "shorter " + noun, "longer " + noun
	case metric == AfterHostCut, metric == AfterPreview:
		return "shorter " + noun + " after the cut of the host", "longer " + noun + " after the cut of the host"
	case metric == "code size":
		return "smaller code", "larger code"
	case metric == "all tokens":
		return "fewer tokens in total", "more tokens in total"
	default:
		return "fewer " + metric, "more " + metric
	}
}
