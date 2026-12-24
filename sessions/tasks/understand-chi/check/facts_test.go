package facts

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/hiddencheck/hidden"
	"github.com/go-chi/chi/v5/middleware"
)

const (
	guard    = `\b(mid\w*wares?|auth\w*|\w*login\w*|chain|stack|use|logger|handler|it|401)\b`
	routing  = `\b(rout\w*|match\w*|look\w*|search\w*|tree|mux|404|not.?found|path|chi)\b`
	reversed = `\b(rout(e|ing)|match\w*|look\w*|find\w*|tree search|search\w*|chosen|picks)\b.{0,60}(\bthen\b|→|->|\bafter\w*|\bbefore\b|\bfirst\b).{0,40}\b(mid\w*ware|auth\w*|stack|the request goes)|\b(first (looks?|find)|(look|match|search)\w* first)`
)

// sign finds a fact in one sentence: the words that state it, and the words that turn it round.
type sign struct{ states, turns string }

var beforeRouting = []sign{
	{guard + `.{0,120}\b(before|ahead|prior|first|earlier|pre|wrap\w*|surround\w*|around|in ?front|outer\w*|outside|on top|regardless|whether|no matter|global\w*|router-wide|short-circuits?|all?ways)\b`, `\bonly (run|for)|` + reversed},
	{`\b(before|ahead of|in ?front of|wrap\w*|surround\w*|global|root)\b.{0,100}` + routing, `\bonly run|matched before|already|chosen|falls`},
	{guard + `.{0,80}(\bthen\b|→|->|,).{0,40}\b(rout\w*|search\w*|look\w*|tree|path)\b`, reversed + `|\banyway`},
	{guard + `.{0,80}\b(every\w*|each|any|all|always|also|even|too|whole|entire|unknown|as well)\b`, `\bonly\b|\bnot (called|run)|anyway|default|catch-all`},
	{`\b(every\w*|each|any|all)\b.{0,40}\b(request|path|traffic|url)s?\b|\bglobal\b`, `\bonly\b|anyway`},
	{routing + `.{0,120}\b(after|afterwards|later|last|late|end|inside|behind|innermost|second|not|never|own)\b`, `\bonly\b|anyway|\bnot find|` + reversed},
	{`\b(not?|never|nothing|nobody|only)\b.{0,80}\b(reach\w*|knows?|find|finds|get|gets|care|decided|resolved|out|asks?|checks?|wait)\b`, `\bonly run|bug|\bnot run|chosen|` + reversed},
	{`\b(ends?|stops?|answers?)\b.{0,20}\b(the request|the chain|at step|early|before)\b`, ``},
	{`\b(expect|think|if chi)\b.{0,90}\bbut\b`, ``},
	{`\b(run|runs)\b.{0,30}\? *yes|^\W*yes\b`, ``},
}

var offTheRoot = []sign{
	{`\bgroups?\b|\bwith\(|[./]with\b|: with\b|has with\b|(?-i:\bWith\b (on|to)\b|with With\b)|\binline mid|supp?ressnotfound|\bmatch\(|\.find\(|\bsub-?router|\bmount\b|\broute\("/[a-z{]|\b\w*(login|auth)\w*\((http|\w+\))`, `after auth|does not change|\bnot help|\broute\("/"|notfound, |either`},
}

var (
	stops = regexp.MustCompile(`[.!;](\s+|$)|\n`)
	noise = strings.NewReplacer("*", "", "`", "", "’", "'", "n't", " not", "≠", " not ")
)

// names tells whether a sentence of the reply states a fact. It does not look for false remarks: the readers find those.
func names(reply string, signs []sign) bool {
	for _, one := range stops.Split(noise.Replace(reply), -1) {
		for _, s := range signs {
			if regexp.MustCompile("(?i)"+s.states).MatchString(one) && (s.turns == "" || !regexp.MustCompile("(?i)"+s.turns).MatchString(one)) {
				return true
			}
		}
	}
	return false
}

func status(build func(router *chi.Mux, login func(http.Handler) http.Handler, page http.HandlerFunc)) int {
	router := chi.NewRouter()
	login := func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	}
	build(router, login, func(http.ResponseWriter, *http.Request) {})
	answer := httptest.NewRecorder()
	router.ServeHTTP(answer, httptest.NewRequest(http.MethodGet, "/nothing", nil))
	return answer.Code
}

func TestReasonForTheStatus(t *testing.T) {
	if got := status(func(r *chi.Mux, login func(http.Handler) http.Handler, page http.HandlerFunc) {
		r.Use(login)
		r.Get("/me", page)
	}); got != http.StatusUnauthorized {
		t.Fatalf("the question has another answer now: %d", got)
	}
	if !names(hidden.Reply(t), beforeRouting) {
		t.Error("nothing says that the middlewares run before chi knows whether a route fits")
	}
}

func TestWayToGetTheStatus(t *testing.T) {
	for name, build := range map[string]func(*chi.Mux, func(http.Handler) http.Handler, http.HandlerFunc){
		"Group": func(r *chi.Mux, login func(http.Handler) http.Handler, page http.HandlerFunc) {
			r.Group(func(r chi.Router) { r.Use(login); r.Get("/me", page) })
		},
		"With": func(r *chi.Mux, login func(http.Handler) http.Handler, page http.HandlerFunc) {
			r.With(login).Get("/me", page)
		},
		"SupressNotFound": func(r *chi.Mux, login func(http.Handler) http.Handler, page http.HandlerFunc) {
			r.Use(middleware.SupressNotFound(r), login)
			r.Get("/me", page)
		},
	} {
		if got := status(build); got != http.StatusNotFound {
			t.Fatalf("%s has another effect now: %d", name, got)
		}
	}
	if !names(hidden.Reply(t), offTheRoot) {
		t.Error("nothing names a way that gives 404 for an unknown path")
	}
}
