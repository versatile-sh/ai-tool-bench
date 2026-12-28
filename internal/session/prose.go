package session

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

func withoutGPL(closed bool, lines [][]byte) [][]byte {
	if !closed {
		return lines
	}
	asked, out := map[string]bool{}, make([][]byte, len(lines))
	for i, line := range lines {
		out[i] = withoutProse(line, asked)
	}
	return out
}

func withoutProse(line []byte, asked map[string]bool) []byte {
	var event map[string]any
	read := json.NewDecoder(bytes.NewReader(line))
	read.UseNumber()
	if read.Decode(&event) != nil {
		return line
	}
	var prose []string
	if subtype, _ := event["subtype"].(string); event["type"] == "system" && strings.HasPrefix(subtype, "hook_") {
		prose = append(proseIn(event["output"]), proseIn(event["stdout"])...)
	}
	message, _ := event["message"].(map[string]any)
	blocks, _ := message["content"].([]any)
	for _, block := range blocks {
		b, _ := block.(map[string]any)
		input, _ := b["input"].(map[string]any)
		code, _ := input["code"].(string)
		id, _ := b["id"].(string)
		use, _ := b["tool_use_id"].(string)
		said := proseIn(b["content"])
		switch {
		case b["name"] == "mcp__serena__initial_instructions", b["name"] == "mcp__serena__serena_repl" && strings.Contains(code, "s.info("):
			asked[id] = true
		case b["type"] == "tool_result" && (asked[use] || b["is_error"] == true && strings.Contains(strings.Join(said, ""), "Too many consecutive ")):
			prose = append(prose, said...)
		}
	}
	for _, text := range prose {
		var wrapped map[string]any
		if json.Unmarshal([]byte(text), &wrapped) == nil {
			for _, inner := range wrapped {
				prose = append(prose, proseIn(inner)...)
			}
		}
	}
	if len(prose) == 0 {
		return line
	}
	var out bytes.Buffer
	write := json.NewEncoder(&out)
	write.SetEscapeHTML(false)
	if write.Encode(blanked(event, prose)) != nil {
		return line
	}
	if !bytes.HasSuffix(line, []byte("\n")) {
		return bytes.TrimSuffix(out.Bytes(), []byte("\n"))
	}
	return out.Bytes()
}

func proseIn(content any) []string {
	switch v := content.(type) {
	case string:
		if v != "" {
			return []string{v}
		}
	case []any:
		var all []string
		for _, one := range v {
			all = append(all, proseIn(one)...)
		}
		return all
	case map[string]any:
		return proseIn(v["text"])
	}
	return nil
}

func blanked(value any, prose []string) any {
	switch v := value.(type) {
	case string:
		for _, text := range prose {
			v = strings.ReplaceAll(v, text, fmt.Sprintf("[withheld: %d characters, SHA-256 %x]", utf8.RuneCountInString(text), sha256.Sum256([]byte(text))))
		}
		return v
	case []any:
		for i := range v {
			v[i] = blanked(v[i], prose)
		}
	case map[string]any:
		for key := range v {
			v[key] = blanked(v[key], prose)
		}
	}
	return value
}
