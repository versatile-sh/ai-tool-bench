package measure

import "testing"

func TestAVerdictNamesWhatWasMeasured(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ board, metric, lower, higher string }{
		{"Command output", "tokens", "shorter output", "longer output"},
		{"Reply style", "tokens_cl100k", "shorter reply", "longer reply"},
		{"Data format", "bytes", "shorter text", "longer text"},
		{"Command output", AfterPreview, "shorter output after the cut of the host", "longer output after the cut of the host"},
		{"Whole jobs", "cost in dollars", "cheaper job", "more expensive job"},
		{"Coding skill", "lines", "fewer lines", "more lines"},
		{"Coding skill", "cost", "cheaper", "more expensive"},
		{"Waiting time", "time in ms", "faster", "slower"},
		{"Waiting time", "processor time in ms", "faster", "slower"},
		{"Waiting time", "peak memory in KiB", "less memory", "more memory"},
		{"Whole jobs", "code size", "smaller code", "larger code"},
		{"Whole jobs", "all tokens", "fewer tokens in total", "more tokens in total"},
	} {
		if lower, higher := Words(c.board, c.metric); lower != c.lower || higher != c.higher {
			t.Errorf("%s, %s: got %q and %q", c.board, c.metric, lower, higher)
		}
	}
}
