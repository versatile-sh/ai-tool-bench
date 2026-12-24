package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
)

type node struct {
	value  any
	path   string
	seen   map[string]bool
	absent bool
}

func readResult(path string) (node, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return node{}, err
	}
	var value any
	if err := json.Unmarshal(content, &value); err != nil {
		return node{}, fmt.Errorf("%s: %w", path, err)
	}
	return node{value: value, seen: map[string]bool{}}, nil
}

func (n node) child(key string, value any) node {
	path := key
	if n.path != "" {
		path = n.path + " > " + key
	}
	return node{value: value, path: path, seen: n.seen}
}

func (n node) at(keys ...string) node {
	for _, key := range keys {
		object, _ := n.value.(map[string]any)
		value, ok := object[key]
		n = n.child(key, value)
		n.absent = !ok
	}
	return n
}

func (n node) has(key string) bool {
	object, _ := n.value.(map[string]any)
	_, ok := object[key]
	return ok
}

func (n node) list() []node {
	values, _ := n.value.([]any)
	nodes := make([]node, len(values))
	for i, value := range values {
		label := strconv.Itoa(i)
		if object, ok := value.(map[string]any); ok {
			if id, ok := object["id"].(string); ok {
				label = id
			} else if arm, ok := object["arm"].(string); ok {
				label = arm
				if against, ok := object["against"].(string); ok {
					label += " vs " + against
				}
				if stat, ok := object["stat"].(string); ok {
					label += fmt.Sprintf(", %s of %s", stat, object["metric"])
				}
			}
		}
		nodes[i] = n.child(label, value)
	}
	return nodes
}

func (n node) keys() []string {
	object, _ := n.value.(map[string]any)
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func (n node) text() string {
	text, _ := n.value.(string)
	return text
}

func (n node) number() *float64 {
	if number, ok := n.value.(float64); ok {
		return &number
	}
	return nil
}

func (n node) leaves() []node {
	if n.absent {
		return nil
	}
	switch value := n.value.(type) {
	case map[string]any:
		var leaves []node
		for _, key := range n.keys() {
			leaves = append(leaves, n.child(key, value[key]).leaves()...)
		}
		return leaves
	case []any:
		var leaves []node
		for _, item := range n.list() {
			leaves = append(leaves, item.leaves()...)
		}
		return leaves
	case string:
		return nil
	}
	return []node{n}
}
