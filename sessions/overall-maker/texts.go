package main

import (
	"encoding/json"
	"fmt"
	"html"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const mostTries = 12

type form struct {
	name, ending string
	least, most  int
	intros       []string
	ask          func(text string) []Question
}

var forms = []form{
	{
		"data", ".json", 4_000, 60_000,
		[]string{"This is `%s` from a project I work with.", "got this file, %s, and three things to look up", "Can you look something up in this JSON for me? It is `%s`.", "Three questions about `%s`:"},
		func(text string) []Question {
			var all any
			if json.Unmarshal([]byte(text), &all) != nil {
				return nil
			}
			return lists(all, "")
		},
	},
	{
		"page", ".html", 6_000, 90_000,
		[]string{"Here is the source of a web page, `%s`.", "saved this page as %s. three questions", "I need three things from the page `%s` that I pasted.", "About this HTML page (`%s`):"},
		func(text string) []Question {
			if strings.Contains(text, "{{") || strings.Contains(text, "<%") || strings.Contains(text, "{%") {
				return nil
			}
			return onPage(unseen.ReplaceAllString(text, ""))
		},
	},
}

func lists(v any, at string) []Question {
	switch v := v.(type) {
	case map[string]any:
		for _, key := range slices.Sorted(maps.Keys(v)) {
			if strings.ContainsAny(key, "./` ") {
				continue
			}
			if qs := lists(v[key], strings.TrimPrefix(at+"."+key, ".")); qs != nil {
				return qs
			}
		}
	case []any:
		if len(v) >= 6 {
			return entries(v, at)
		}
	}
	return nil
}

func columnsOf(list []any) map[string][]string {
	columns := map[string][]string{}
	for _, entry := range list {
		row, ok := entry.(map[string]any)
		if !ok {
			return nil
		}
		for key, value := range row {
			if text, ok := scalar(value); ok {
				columns[key] = append(columns[key], text)
			}
		}
	}
	maps.DeleteFunc(columns, func(_ string, texts []string) bool { return len(texts) != len(list) })
	return columns
}

func entries(list []any, at string) []Question {
	where := "the list `" + at + "`"
	if at == "" {
		where = "the list"
	}
	columns := columnsOf(list)
	names := slices.Sorted(maps.Keys(columns))
	for _, key := range names {
		if different(columns[key]) != len(list) || !slices.ContainsFunc(columns[key], func(text string) bool { return len(text) > 3 }) {
			continue
		}
		for _, field := range names {
			if field == key || different(columns[field]) < 3 {
				continue
			}
			ask := func(n int) Question {
				return Question{fmt.Sprintf("In %s, what is `%s` of the entry whose `%s` is `%s`?", where, field, key, columns[key][n]), aText, columns[field][n]}
			}
			return []Question{ask(len(list) / 3), ask(len(list) * 4 / 5), {"How many entries does " + where + " have?", aText, strconv.Itoa(len(list))}}
		}
	}
	return nil
}

func scalar(v any) (string, bool) {
	switch v := v.(type) {
	case string:
		return v, usable(v, 1, 70)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), v != 0 && v == math.Trunc(v) && math.Abs(v) < 1e15
	}
	return "", false
}

func different(texts []string) int { return len(slices.Compact(slices.Sorted(slices.Values(texts)))) }

var (
	unseen  = regexp.MustCompile(`(?is)<!--.*?-->|<script\b.*?</script>|<style\b.*?</style>|<svg\b.*?</svg>|<template\b.*?</template>|<noscript\b.*?</noscript>`)
	links   = regexp.MustCompile(`(?is)<a\b[^>]*?\shref="([^"]+)"[^>]*>(.*?)</a>`)
	heading = regexp.MustCompile(`(?is)<h[1-6]\b[^>]*>(.*?)</h[1-6]>`)
	tag     = regexp.MustCompile(`(?s)<[^>]*>`)
)

func shown(markup string) string {
	return strings.Join(strings.Fields(html.UnescapeString(tag.ReplaceAllString(markup, ""))), " ")
}

func onPage(text string) []Question {
	to, titles, all := map[string][]string{}, []string{}, []string{}
	for _, m := range links.FindAllStringSubmatch(text, -1) {
		name := shown(m[2])
		to[name] = append(to[name], html.UnescapeString(m[1]))
		all = append(all, name)
	}
	good := slices.DeleteFunc(all, func(name string) bool {
		return !usable(name, 4, 60) || len(to[name]) != 1 || !usable(to[name][0], 5, 150) || strings.ContainsAny(to[name][0], " ,")
	})
	for _, m := range heading.FindAllStringSubmatch(text, -1) {
		titles = append(titles, shown(m[1]))
	}
	if len(good) < 4 || len(titles) < 4 {
		return nil
	}
	n := len(titles) / 2
	if n+1 >= len(titles) || !usable(titles[n], 3, 70) || !usable(titles[n+1], 3, 70) || slices.Index(titles, titles[n]) != n || slices.Contains(titles[n+1:], titles[n]) {
		return nil
	}
	link := func(name string) Question {
		return Question{"What address does the link `" + name + "` have, as written in the page?", aText, to[name][0]}
	}
	return []Question{link(good[len(good)/3]), {"Which heading comes right after the heading `" + titles[n] + "`?", aText, titles[n+1]}, link(good[len(good)*4/5])}
}
