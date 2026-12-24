package facts

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/allegro/bigcache/v3"
	"github.com/allegro/bigcache/v3/hiddencheck/hidden"
)

const (
	reading = `\b(get|gets|calls?|read|reads|reading|access\w*|activ\w*|click\w*|visit\w*|pages?)\b`
	denied  = `\b(not|no|never|nothing|neither|nor|without|cannot|alone|absolute|only|just)\b`
	renewal = `\b(renew|extend|refresh|reset|restart|prolong|slid|touch|bump|updat|chang|influenc|affect|effect|matter|count|alive|differ|timestamp|idle|timeout|keep|move|sliding|lru|help)\w*`
	writing = `\b(set|append|writ\w*|wrote|stor\w*|insert\w*|login|saved?|overwrit\w*)\b`
	leaving = `\b(evict|remov|clean|clear|delet|drop|go|goes|disappear|purg|swe)\w*`
)

// sign finds a fact in one sentence: the words that state it, and the words that turn it round.
type sign struct{ states, turns string }

var noRenewal = []sign{
	{reading + `.{0,80}` + denied + `.{0,60}` + renewal, `\bonly (entries|a user|when|if)|not (older|logged)`},
	{denied + `.{0,40}` + renewal + `.{0,60}` + reading, `\bonly (entries|a user|when|if)`},
	{denied + `.{0,30}` + reading + `.{0,40}` + renewal, `\bonly|not (older|logged)`},
	{denied + ` (sliding|idle|lru|touch|reset|renewal|refresh|new time)`, ``},
	{reading + `.{0,60}\b(alone|as it is|untouched|unchanged)\b`, ``},
	{reading + `.{0,60}` + renewal + `.{0,60}(\? *no\b|\bbut (it|they|that|this|there) (does|do|is|are) no)`, ``},
	{`\b(only|just|need|have to|must|unless|until)\b.{0,40}` + writing, leaving},
	{writing + ` again\b|^\W*(\d\W+)?(just |only )?(the )?(writes?|set)( only| count)?\W*$`, ``},
	{`\b(count\w*|measured|age|clock|time\w*|lifetime|start\w*|based|fixed|from|since|ends|after the( last)?)\b.{0,60}` + writing, `\breads? and|\bget writes|as well as|` + leaving},
	{writing + `.{0,40}\b(renews?|time|timestamp|clock|count)\b`, `\b(reads?|get)\b.{0,30}` + writing + `|as well as|\band reads?\b`},
	{`\b(logged|thrown|kicked) out|\blog in again|\bout after\b|\btoo old\b`, `\bnot (logged|thrown|kicked)|\bonly (logged|when|if|after|a user|users)|\binactive|\bidle|\?`},
	{`\b(logged|thrown|kicked) out\b.{0,20}\? *yes`, ``},
}

var noCleaner = []sign{
	{denied + `.{0,50}\b(clean\w*|evict\w*|goroutine|sweep\w*|remov\w*|delet\w*|dropp\w*|check\w*|enforc\w*|bug|ticker|age|expiry|time|schedule|guarantee|limit|action|there)\b`, `\bonly (entries|for a moment|see)|renew`},
	{`\b(clean\w*|goroutine|ticker|sweep\w*|job|removal|eviction|expiry)\b.{0,60}\b(not|no|never|nobody|off|disabled|disables|only|none)\b`, `renew`},
	{`\b(off|disable\w*)\b.{0,40}\b(clean\w*|cleanup|goroutine|evict\w*|job)|\bswitched off\b`, ``},
	{`\b(until|on|when|by|at|as)\b.{0,50}` + writing, renewal},
	{leaving + `.{0,60}` + writing, ``},
	{writing + `.{0,60}` + leaving, ``},
	{`\b(lazy|lazily|by design|ignores?|blind|physically|old or not|still in memory)\b`, ``},
	{`\bexpired\b.{0,20}\b(not|still)\b`, ``},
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

func open(t *testing.T) *bigcache.BigCache {
	t.Helper()
	config := bigcache.DefaultConfig(time.Second)
	config.Shards, config.MaxEntriesInWindow, config.CleanWindow, config.Verbose = 1, 16, 0, false
	cache, err := bigcache.New(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	if err := cache.Set("a", []byte("value")); err != nil {
		t.Fatal(err)
	}
	return cache
}

func age(t *testing.T, cache *bigcache.BigCache) uint64 {
	t.Helper()
	entries := cache.Iterator()
	entries.SetNext()
	entry, err := entries.Value()
	if err != nil {
		t.Fatal(err)
	}
	return entry.Timestamp()
}

func TestReadingDoesNotRenew(t *testing.T) {
	cache := open(t)
	before := age(t, cache)
	time.Sleep(1100 * time.Millisecond)
	if _, err := cache.Get("a"); err != nil || age(t, cache) != before {
		t.Fatalf("the question has another answer now: %v", err)
	}
	if !names(hidden.Reply(t), noRenewal) {
		t.Error("nothing says that a read leaves the age of an entry as it is")
	}
}

func TestWhyAnOldEntryIsStillThere(t *testing.T) {
	cache := open(t)
	time.Sleep(3100 * time.Millisecond)
	if _, err := cache.Get("a"); err != nil {
		t.Fatalf("the question has another answer now: %v", err)
	}
	if err := cache.Set("b", []byte("value")); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Get("a"); err == nil {
		t.Fatal("writing does not remove an old entry any more")
	}
	if !names(hidden.Reply(t), noCleaner) {
		t.Error("nothing says that no cleaner runs or that Get does not look at the age")
	}
}
