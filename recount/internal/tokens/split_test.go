package tokens

import (
	"slices"
	"testing"
)

func TestSplit(t *testing.T) {
	for name, test := range map[string]struct {
		next func([]rune, int) int
		text string
		want []string
	}{
		"o200k keeps a contraction with its word":     {nextO200K, "don't DON'T", []string{"don't", " DON'T"}},
		"cl100k cuts a contraction from its word":     {nextCL100K, "don't", []string{"don", "'t"}},
		"o200k cuts where a capital starts":           {nextO200K, "helloWorld HTTPServer", []string{"hello", "World", " HTTPServer"}},
		"cl100k keeps mixed case together":            {nextCL100K, "helloWorld", []string{"helloWorld"}},
		"o200k gives back capitals after a mark":      {nextO200K, "字AB", []string{"字", "AB"}},
		"digits go in groups of three":                {nextO200K, "1234567", []string{"123", "456", "7"}},
		"o200k takes slashes after symbols":           {nextO200K, "://\n/a", []string{"://\n/", "a"}},
		"cl100k stops symbols at a slash after lines": {nextCL100K, "://\n/a", []string{"://\n", "/a"}},
		"spaces leave one for the next word":          {nextO200K, "a   b", []string{"a", "  ", " b"}},
		"spaces end at the last line break":           {nextO200K, "a \n\n  b", []string{"a", " \n\n", " ", " b"}},
		"o200k cuts final spaces after a line break":  {nextO200K, "a\n  ", []string{"a", "\n", "  "}},
		"cl100k keeps final spaces whole":             {nextCL100K, "a\n  ", []string{"a", "\n  "}},
		"a prefix joins the letters after it":         {nextO200K, "_name\tkey", []string{"_name", "\tkey"}},
		"a single space before a digit stands alone":  {nextO200K, "a 1", []string{"a", " ", "1"}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := split(test.text, test.next); !slices.Equal(got, test.want) {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}
