package fakemodel

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const asked = `{"model":"m","stream":true,"tools":[{}],"messages":[{"role":"user"}]}`

func ask(t *testing.T, s *Server, body string, headers map[string]string) (status int, header http.Header, text string) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/messages", strings.NewReader(body))
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)
	raw, err := io.ReadAll(w.Result().Body)
	if err != nil {
		t.Fatal(err)
	}
	return w.Code, w.Result().Header, string(raw)
}

func seen(t *testing.T, log *bytes.Buffer) Seen {
	t.Helper()
	var s Seen
	if err := json.Unmarshal(log.Bytes(), &s); err != nil {
		t.Fatal(err)
	}
	log.Reset()
	return s
}

func TestTheServerStreamsTheTurnThatFits(t *testing.T) {
	var log bytes.Buffer
	s := New(Script{Turns: []Turn{
		{Blocks: []Block{{Type: "thinking", Text: "well then"}, {Type: "tool_use", Name: "Bash", Input: map[string]any{"command": "ls"}}}, Usage: Usage{Input: 2, CacheWrite1h: 3, Output: 40}},
		{Blocks: []Block{{Type: "text", Text: "all done", MS: 30}}},
	}}, &log)
	_, _, text := ask(t, s, asked, nil)
	for _, part := range []string{`"thinking_delta"`, `"signature_delta"`, `"stop_reason":"tool_use"`, `"output_tokens":40`, `"ephemeral_1h_input_tokens":3`, `"cache_creation_input_tokens":3`} {
		if !strings.Contains(text, part) {
			t.Errorf("%s is missing in %s", part, text)
		}
	}
	if got := seen(t, &log); !got.Main || got.Turn != 0 || len(got.Sent) != 2 {
		t.Errorf("logged %+v", got)
	}
	_, _, text = ask(t, s, strings.Replace(asked, `{"role":"user"}`, `{"role":"user"},{"role":"assistant"},{"role":"user"}`, 1), nil)
	got := seen(t, &log)
	if !strings.Contains(text, `"text":"all "`) || !strings.Contains(text, `"end_turn"`) || got.Turn != 1 || got.Sent[0].To-got.Sent[0].From < 25 {
		t.Errorf("logged %+v for %s", got, text)
	}
}

func TestSmallJobsOfTheClientDoNotUseUpTheScript(t *testing.T) {
	var log bytes.Buffer
	s := New(Script{Turns: []Turn{{Status: http.StatusInternalServerError}}}, &log)
	status, _, text := ask(t, s, `{"model":"small","messages":[{"role":"user"}]}`, nil)
	if got := seen(t, &log); status != http.StatusOK || !strings.Contains(text, `"text":"ok"`) || got.Main || got.Turn != -1 {
		t.Errorf("%d %s, logged %+v", status, text, got)
	}
}

func TestErrorsAndLimitsAreSentAsWritten(t *testing.T) {
	var log bytes.Buffer
	s := New(Script{Turns: []Turn{{Status: http.StatusTooManyRequests, Headers: map[string]string{"X-Limit": "rejected"}}}}, &log)
	status, header, text := ask(t, s, asked, nil)
	if status != http.StatusTooManyRequests || header.Get("X-Limit") != "rejected" || !strings.Contains(text, "rate_limit_error") {
		t.Errorf("%d %v %s", status, header, text)
	}
}

func TestTheLogNamesTheSignInButNeverItsValue(t *testing.T) {
	for want, headers := range map[string]map[string]string{
		"": nil, "key": {"X-Api-Key": "value-one"}, "token": {"Authorization": "Bearer value-two"},
		"key+token": {"X-Api-Key": "value-one", "Authorization": "Bearer value-two"},
	} {
		var log bytes.Buffer
		ask(t, New(Script{}, &log), asked, headers)
		if strings.Contains(log.String(), "value-") {
			t.Errorf("the log holds a value: %s", log.String())
		}
		if got := seen(t, &log).SignIn; got != want {
			t.Errorf("sign-in is %q, want %q", got, want)
		}
	}
}
