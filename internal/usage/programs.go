package usage

import (
	"regexp"
	"slices"
	"strings"
)

var (
	shells   = []string{"sh", "bash", "dash", "zsh"}
	before   = []string{"sudo", "time", "then", "do", "else", "if", "elif", "while", "until", "!", "{", "nohup", "exec", "command"}
	carriers = []string{"timeout", "xargs", "env", "nice", "stdbuf"}
	closers  = []string{"done", "fi", "esac", "}"}
	carried  = regexp.MustCompile(`^(-.*|[0-9.]+[smhd]?|\{\}|\w+=.*)$`)
	textFlag = regexp.MustCompile(`\s-\w*c\s+`)
)

// Programs returns every command of a shell line as its words from the program on. It also finds the commands in a
// substitution, after a carrier such as xargs, and in the text that another shell gets with -c.
func Programs(line string) [][]string {
	line = WithoutHereDocuments(line)
	var out [][]string
	for _, pipeline := range Pipelines(line) {
		for _, part := range pipeline {
			for command := range strings.SplitSeq(part, " & ") {
				words := program(command)
				if len(words) == 0 {
					continue
				}
				out = append(out, words)
				if at := textFlag.FindStringIndex(command); at != nil && slices.Contains(shells, words[0]) {
					out = append(out, Programs(unquoted(command[at[1]:]))...)
				}
			}
		}
	}
	for _, inner := range substitutions(line) {
		out = append(out, Programs(inner)...)
	}
	return out
}

func program(command string) []string {
	words, skipped := strings.FieldsFunc(command, space), false
	for len(words) > 0 {
		head := strings.TrimLeft(words[0], "({")
		head = head[strings.LastIndexByte(head, '/')+1:]
		flag := strings.HasPrefix(head, "-")
		switch {
		case slices.Contains(carriers, head):
			for words = words[1:]; len(words) > 0 && carried.MatchString(words[0]); {
				words = words[1:]
			}
			continue
		case slices.Contains(before, head):
			skipped = true
		case head == "" || assignment.MatchString(words[0]) || flag && skipped:
		case flag || slices.Contains(closers, head):
			return nil
		default:
			return append([]string{head}, words[1:]...)
		}
		words = words[1:]
	}
	return nil
}

func unquoted(text string) string {
	if quote := text[:min(1, len(text))]; quote == "'" || quote == `"` {
		if end := strings.LastIndex(text[1:], quote); end >= 0 {
			return text[1 : end+1]
		}
	}
	return text
}

func substitutions(line string) (out []string) {
	quote := byte(0)
	for i := 0; i < len(line); i++ {
		switch c := line[i]; {
		case c == '\\' && quote != '\'':
			i++
		case c == quote:
			quote = 0
		case quote == 0 && (c == '\'' || c == '"'):
			quote = c
		case quote == '\'':
		case c == '`':
			if end := strings.IndexByte(line[i+1:], '`'); end >= 0 {
				out, i = append(out, line[i+1:i+1+end]), i+1+end
			}
		case strings.IndexByte("$<>", c) >= 0 && strings.HasPrefix(line[i+1:], "("):
			inner := balanced(line[i+2:])
			out, i = append(out, inner), i+2+len(inner)
		}
	}
	return out
}

func balanced(text string) string {
	open := 1
	for i := range len(text) {
		switch text[i] {
		case '(':
			open++
		case ')':
			if open--; open == 0 {
				return text[:i]
			}
		}
	}
	return text
}
