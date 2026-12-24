package result

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Entry is one key of an Ordered object.
type Entry[T any] struct {
	Key   string
	Value T
}

// Ordered is a JSON object that keeps the order of its keys, so the same result always gives the same bytes.
type Ordered[T any] []Entry[T]

// Get returns the value of a key and whether it exists.
func (o Ordered[T]) Get(key string) (T, bool) {
	for _, e := range o {
		if e.Key == key {
			return e.Value, true
		}
	}
	var none T
	return none, false
}

// Set replaces the value of a key or adds the key at the end.
func (o *Ordered[T]) Set(key string, value T) {
	for i, e := range *o {
		if e.Key == key {
			(*o)[i].Value = value
			return
		}
	}
	*o = append(*o, Entry[T]{key, value})
}

// Keys lists the keys in order.
func (o Ordered[T]) Keys() []string {
	keys := make([]string, len(o))
	for i, e := range o {
		keys[i] = e.Key
	}
	return keys
}

// MarshalJSON writes the keys in order.
func (o Ordered[T]) MarshalJSON() ([]byte, error) {
	var out bytes.Buffer
	out.WriteByte('{')
	for i, e := range o {
		if i > 0 {
			out.WriteByte(',')
		}
		if err := encode(&out, e.Key); err != nil {
			return nil, err
		}
		out.WriteByte(':')
		if err := encode(&out, e.Value); err != nil {
			return nil, err
		}
	}
	out.WriteByte('}')
	return out.Bytes(), nil
}

// UnmarshalJSON reads the keys in the order of the file.
func (o *Ordered[T]) UnmarshalJSON(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	open, err := dec.Token()
	if err != nil {
		return err
	}
	if open != json.Delim('{') {
		return fmt.Errorf("expected an object, got %v", open)
	}
	*o = Ordered[T]{}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		var value T
		if err := dec.Decode(&value); err != nil {
			return err
		}
		*o = append(*o, Entry[T]{key.(string), value})
	}
	return nil
}

// Group holds the metrics of a part of the items and, when known, its facts and right answers, in one flat JSON object.
type Group struct {
	Metrics Ordered[Paired]
	Facts   *Facts
	Answers Ordered[Quality]
}

// MarshalJSON writes the metrics first and what is known about quality after them.
func (g Group) MarshalJSON() ([]byte, error) {
	flat := make(Ordered[any], 0, len(g.Metrics)+3)
	for _, e := range g.Metrics {
		flat = append(flat, Entry[any]{e.Key, e.Value})
	}
	if g.Facts != nil {
		flat = append(flat, Entry[any]{"facts_kept", g.Facts.Kept}, Entry[any]{"facts_wanted", g.Facts.Wanted})
	}
	if g.Answers != nil {
		flat = append(flat, Entry[any]{"answers", g.Answers})
	}
	return flat.MarshalJSON()
}

// UnmarshalJSON separates the metrics from what is known about quality.
func (g *Group) UnmarshalJSON(raw []byte) error {
	var flat Ordered[json.RawMessage]
	if err := json.Unmarshal(raw, &flat); err != nil {
		return err
	}
	*g = Group{}
	for _, e := range flat {
		var err error
		switch e.Key {
		case "facts_kept", "facts_wanted":
			if g.Facts == nil {
				g.Facts = &Facts{}
			}
			target := &g.Facts.Kept
			if e.Key == "facts_wanted" {
				target = &g.Facts.Wanted
			}
			err = json.Unmarshal(e.Value, target)
		case "answers":
			err = json.Unmarshal(e.Value, &g.Answers)
		default:
			var p Paired
			err = json.Unmarshal(e.Value, &p)
			g.Metrics = append(g.Metrics, Entry[Paired]{e.Key, p})
		}
		if err != nil {
			return fmt.Errorf("%s: %w", e.Key, err)
		}
	}
	return nil
}

// JSON renders any published value with the one format used in results/.
func JSON(value any) ([]byte, error) {
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(value); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func encode(out *bytes.Buffer, value any) error {
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return err
	}
	out.Truncate(out.Len() - 1)
	return nil
}
