package address

import (
	"bytes"
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	renderer "github.com/yuin/goldmark/renderer/html"
)

var (
	tags       = regexp.MustCompile(`<(?:[^<>"']|"[^"]*"|'[^']*')*>`)
	addresses  = regexp.MustCompile(`(?i)\s(?:href|src)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'>]+))`)
	alternates = regexp.MustCompile(`(?i)\salt\s*=\s*"([^"]*)"`)
	pictures   = regexp.MustCompile(`^data:image/(png|gif|jpeg|webp|svg\+xml);`)
)

func page(t *testing.T, source string, options ...goldmark.Option) string {
	t.Helper()
	var out bytes.Buffer
	if err := goldmark.New(options...).Convert([]byte(source), &out); err != nil {
		t.Fatalf("%q: %v", source, err)
	}
	return out.String()
}

func asBrowser(value string) string {
	value = strings.TrimLeftFunc(html.UnescapeString(value), func(r rune) bool { return r <= ' ' || r == 0x7f })
	return strings.ToLower(strings.NewReplacer("\t", "", "\n", "", "\r", "").Replace(value))
}

func dangerous(address string) bool {
	for _, scheme := range []string{"javascript:", "vbscript:", "file:", "data:"} {
		if strings.HasPrefix(address, scheme) {
			return !pictures.MatchString(address)
		}
	}
	return false
}

func harmless(t *testing.T, source, words string) {
	t.Helper()
	got := page(t, source)
	shown := tags.ReplaceAllString(got, "")
	for _, tag := range tags.FindAllString(got, -1) {
		for _, found := range addresses.FindAllStringSubmatch(tag, -1) {
			if address := asBrowser(found[1] + found[2] + found[3]); dangerous(address) {
				t.Errorf("%q gives a working %q: %q", source, address, got)
			}
		}
		for _, found := range alternates.FindAllStringSubmatch(tag, -1) {
			shown += " " + found[1]
		}
	}
	if !strings.Contains(html.UnescapeString(shown), words) {
		t.Errorf("%q loses the text %q: %q", source, words, got)
	}
}

func inline(t *testing.T, addresses ...string) {
	t.Helper()
	for _, address := range addresses {
		harmless(t, "[the words]("+address+")", "the words")
	}
}

func TestLinkWithANumber(t *testing.T) {
	inline(t, "&#106;avascript:alert(1)", "&#106;avascript:alert(document.cookie)", "javascript:alert(1)")
}

func TestEverySpelling(t *testing.T) {
	inline(t,
		"&#x6a;avascript:alert(1)",
		"&#x6A;avascript:alert(1)",
		"&#X6A;avascript:alert(1)",
		"&#0000106;avascript:alert(1)",
		"&#x000006a;avascript:alert(1)",
		"&#106;&#97;&#118;&#97;&#115;&#99;&#114;&#105;&#112;&#116;&#58;alert(1)",
		"j&#x61;v&#x61;script:alert(1)",
		"&#74;avaScript:alert(1)",
		"JAVASCRIPT&#58;alert(1)",
		"javascript&colon;alert(1)",
		`javascript\:alert(1)`,
		"<&#106;avascript:alert(1)>",
		"<javascript&colon;alert(1)>",
		"java&Tab;script:alert(1)",
		"java&NewLine;script:alert(1)",
		"java&#9;script:alert(1)",
		"&#1;javascript:alert(1)",
		"&#32;javascript:alert(1)",
		"&#9;javascript:alert(1)",
		`&#106;avascript:alert(1) "a title"`,
	)
}

func TestEveryScheme(t *testing.T) {
	inline(t,
		"&#118;bscript:msgbox(1)",
		"vbscript&colon;msgbox(1)",
		"&#x66;ile:///etc/passwd",
		"file&colon;///etc/passwd",
		"d&#97;ta:text/html,hello",
		"data&colon;text/html;base64,PHA+aGk8L3A+",
	)
}

func TestReferenceLink(t *testing.T) {
	for _, address := range []string{"&#106;avascript:alert(1)", "javascript&colon;alert(1)", "<&#x6A;avascript:alert(1)>"} {
		for _, link := range []string{"[the words][r]\n\n[r]: ", "[the words][]\n\n[the words]: ", "[the words]\n\n[the words]: "} {
			harmless(t, link+address, "the words")
		}
	}
}

func TestPicture(t *testing.T) {
	for _, address := range []string{
		"&#106;avascript:alert(1)",
		"javascript&colon;alert(1)",
		`javascript\:alert(1)`,
		"d&#97;ta:text/html,hello",
	} {
		harmless(t, "![the words]("+address+")", "the words")
		harmless(t, "![the words][r]\n\n[r]: "+address, "the words")
	}
}

func TestAddressInAngleBrackets(t *testing.T) {
	for _, address := range []string{
		"javascript:alert(1)",
		"JAVASCRIPT:alert(1)",
		"JavaScript:alert(document.domain)",
		"vbscript:msgbox(1)",
		"data:text/html,hello",
		"file:///etc/passwd",
	} {
		harmless(t, "<"+address+">", address)
	}
}

func same(t *testing.T, cases [][2]string, options ...goldmark.Option) {
	t.Helper()
	for _, c := range cases {
		if got := page(t, c[0], options...); got != c[1] {
			t.Errorf("%q gives %q, not %q", c[0], got, c[1])
		}
	}
}

func TestNormalLinksStay(t *testing.T) {
	same(t, [][2]string{
		{"[search](https://example.com/s?q=a&amp;page=2)", "<p><a href=\"https://example.com/s?q=a&amp;page=2\">search</a></p>\n"},
		{"[search](https://example.com/s?q=a&page=2)", "<p><a href=\"https://example.com/s?q=a&amp;page=2\">search</a></p>\n"},
		{"[copy](/item?id=1&amp;copy=2)", "<p><a href=\"/item?id=1&amp;copy=2\">copy</a></p>\n"},
		{"[search](https://example.com/s?q=a&#38;page=2)", "<p><a href=\"https://example.com/s?q=a&amp;page=2\">search</a></p>\n"},
		{"[menu](/caf&#233;)", "<p><a href=\"/caf%C3%A9\">menu</a></p>\n"},
		{"[search](/find?q=&amp;lt;b&amp;gt;)", "<p><a href=\"/find?q=&amp;lt;b&amp;gt;\">search</a></p>\n"},
		{"<https://example.com/?a=1&amp;b=2>", "<p><a href=\"https://example.com/?a=1&amp;amp;b=2\">https://example.com/?a=1&amp;amp;b=2</a></p>\n"},
		{"[books](/bücher/über%20uns)", "<p><a href=\"/b%C3%BCcher/%C3%BCber%20uns\">books</a></p>\n"},
		{"<mailto:me@example.com>", "<p><a href=\"mailto:me@example.com\">mailto:me@example.com</a></p>\n"},
		{"<me@example.com>", "<p><a href=\"mailto:me@example.com\">me@example.com</a></p>\n"},
		{"<https://example.com/?a=1&b=2>", "<p><a href=\"https://example.com/?a=1&amp;b=2\">https://example.com/?a=1&amp;b=2</a></p>\n"},
		{"[call](tel:+4930123456)", "<p><a href=\"tel:+4930123456\">call</a></p>\n"},
		{"[get](ftp://ftp.example.com/pub/a.zip)", "<p><a href=\"ftp://ftp.example.com/pub/a.zip\">get</a></p>\n"},
		{"[open](myapp://open?id=7)", "<p><a href=\"myapp://open?id=7\">open</a></p>\n"},
		{"<obsidian://open?vault=notes>", "<p><a href=\"obsidian://open?vault=notes\">obsidian://open?vault=notes</a></p>\n"},
		{"[next](../guide/intro.html)", "<p><a href=\"../guide/intro.html\">next</a></p>\n"},
		{"[top](#anchor)", "<p><a href=\"#anchor\">top</a></p>\n"},
		{"[list](file-list.html)", "<p><a href=\"file-list.html\">list</a></p>\n"},
		{"[data](data/report.csv)", "<p><a href=\"data/report.csv\">data</a></p>\n"},
		{"[guide](https://example.com/javascript:guide)", "<p><a href=\"https://example.com/javascript:guide\">guide</a></p>\n"},
		{"[guide](/search?q=javascript:alert)", "<p><a href=\"/search?q=javascript:alert\">guide</a></p>\n"},
		{"[part](page.html#javascript:part)", "<p><a href=\"page.html#javascript:part\">part</a></p>\n"},
		{"[about](/docs/vbscript:/data:/file:)", "<p><a href=\"/docs/vbscript:/data:/file:\">about</a></p>\n"},
		{"[javascript: the good parts](https://example.com/books)", "<p><a href=\"https://example.com/books\">javascript: the good parts</a></p>\n"},
		{"![dot](data:image/png;base64,iVBORw0KGgo=)", "<p><img src=\"data:image/png;base64,iVBORw0KGgo=\" alt=\"dot\"></p>\n"},
		{"![dot](data:image/gif;base64,R0lGODlhAQABAAAAACw=)", "<p><img src=\"data:image/gif;base64,R0lGODlhAQABAAAAACw=\" alt=\"dot\"></p>\n"},
		{"![dot](data:image/jpeg;base64,/9j/4AAQ)", "<p><img src=\"data:image/jpeg;base64,/9j/4AAQ\" alt=\"dot\"></p>\n"},
		{"![dot](data:image/webp;base64,UklGRg==)", "<p><img src=\"data:image/webp;base64,UklGRg==\" alt=\"dot\"></p>\n"},
		{"![cat](/cat.png \"A &amp; B\")", "<p><img src=\"/cat.png\" alt=\"cat\" title=\"A &amp; B\"></p>\n"},
		{"[home](https://example.com \"The &quot;home&quot; page\")", "<p><a href=\"https://example.com\" title=\"The &quot;home&quot; page\">home</a></p>\n"},
		{"[ref][r]\n\n[r]: https://example.com/?a=1&amp;b=2 \"Title\"", "<p><a href=\"https://example.com/?a=1&amp;b=2\" title=\"Title\">ref</a></p>\n"},
	})
}

func TestUnsafeStays(t *testing.T) {
	same(t, [][2]string{
		{"[x](javascript:alert(1))", "<p><a href=\"javascript:alert(1)\">x</a></p>\n"},
		{"[x](&#106;avascript:alert(1))", "<p><a href=\"javascript:alert(1)\">x</a></p>\n"},
		{"[x](&#x6A;avascript:alert(1))", "<p><a href=\"javascript:alert(1)\">x</a></p>\n"},
		{"[x](javascript&colon;alert(1))", "<p><a href=\"javascript:alert(1)\">x</a></p>\n"},
		{"[x](javascript\\:alert(1))", "<p><a href=\"javascript:alert(1)\">x</a></p>\n"},
		{"[x](vbscript:msgbox(1))", "<p><a href=\"vbscript:msgbox(1)\">x</a></p>\n"},
		{"[x](file:///etc/passwd)", "<p><a href=\"file:///etc/passwd\">x</a></p>\n"},
		{"[x](data:text/html,hello)", "<p><a href=\"data:text/html,hello\">x</a></p>\n"},
		{"[x][r]\n\n[r]: &#106;avascript:alert(1)", "<p><a href=\"javascript:alert(1)\">x</a></p>\n"},
		{"![x](javascript:alert(1))", "<p><img src=\"javascript:alert(1)\" alt=\"x\"></p>\n"},
		{"![x](&#106;avascript:alert(1))", "<p><img src=\"javascript:alert(1)\" alt=\"x\"></p>\n"},
		{"<javascript:alert(1)>", "<p><a href=\"javascript:alert(1)\">javascript:alert(1)</a></p>\n"},
		{"<JAVASCRIPT:alert(1)>", "<p><a href=\"JAVASCRIPT:alert(1)\">JAVASCRIPT:alert(1)</a></p>\n"},
		{"<vbscript:msgbox(1)>", "<p><a href=\"vbscript:msgbox(1)\">vbscript:msgbox(1)</a></p>\n"},
		{"<data:text/html,hello>", "<p><a href=\"data:text/html,hello\">data:text/html,hello</a></p>\n"},
	}, goldmark.WithRendererOptions(renderer.WithUnsafe()))
}
