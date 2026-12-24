package main

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/sessions/skills/unslop/judge/prose"
)

type page struct {
	raw   string
	words []prose.Word
	code  string
}

func open(name, raw string) (page, error) {
	if !strings.HasSuffix(name, ".go") {
		return page{raw: raw, words: prose.Read(raw)}, nil
	}
	parsed, err := parser.ParseFile(token.NewFileSet(), name, raw, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return page{}, errors.New("the file is no valid Go any more")
	}
	comments := []string{}
	for _, group := range parsed.Comments {
		comments = append(comments, group.Text())
	}
	text := strings.Join(comments, "\n")
	return page{raw: text, words: prose.Read(text), code: codeOnly(parsed, raw)}, nil
}

func codeOnly(parsed *ast.File, raw string) string {
	files, out := token.NewFileSet(), strings.Builder{}
	for _, group := range parsed.Comments {
		for _, c := range group.List {
			if strings.HasPrefix(c.Text, "//go:") {
				out.WriteString(c.Text + "\n")
			}
		}
	}
	var s scanner.Scanner
	s.Init(files.AddFile("", files.Base(), len(raw)), []byte(raw), nil, 0)
	for {
		switch _, kind, text := s.Scan(); kind {
		case token.EOF:
			return out.String()
		case token.SEMICOLON:
		default:
			out.WriteString(kind.String() + " " + text + "\n")
		}
	}
}
