package measure

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestWhatAnAgentSeesDependsOnItsHost(t *testing.T) {
	t.Parallel()
	short, long := strings.Repeat("é", HostLimit), strings.Repeat("é", HostLimit+1)
	for _, metric := range []string{AfterHostCut, AfterPreview} {
		if seen, cuts := HostView(metric, short); !cuts || seen != short {
			t.Errorf("%s changed a text of exactly the limit", metric)
		}
	}
	if seen, _ := HostView(AfterHostCut, long); seen != short {
		t.Errorf("the cut keeps %d characters", utf8.RuneCountInString(seen))
	}
	seen, _ := HostView(AfterPreview, long)
	if strings.Count(seen, "é") != previewLimit || !strings.Contains(seen, "Output too large (58.6KB)") {
		t.Errorf("the preview is %.200q", seen)
	}
	if seen, cuts := HostView("tokens", long); cuts || seen != long {
		t.Error("a plain count has no host")
	}
}

func TestTheNoticeOfAHostIsNoInformation(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("é", HostLimit+1)
	if seen, cuts := HostText(AfterPreview, long); !cuts || seen != strings.Repeat("é", 2000) {
		t.Errorf("got %d characters", utf8.RuneCountInString(seen))
	}
	for metric, want := range map[string]string{AfterHostCut: long[:2*HostLimit], "bytes": long} {
		if seen, _ := HostText(metric, long); seen != want {
			t.Errorf("%s: got %d characters", metric, utf8.RuneCountInString(seen))
		}
	}
	if seen, _ := HostText(AfterPreview, "short"); seen != "short" {
		t.Errorf("got %q", seen)
	}
}
