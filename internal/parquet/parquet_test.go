package parquet

import (
	"cmp"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/klauspost/compress/snappy"
	"github.com/klauspost/compress/zstd"
)

type field struct {
	id    int
	value any
}

func encoded(value any) (kind byte, out []byte) {
	switch v := value.(type) {
	case int:
		return thriftI64, binary.AppendVarint(nil, int64(v))
	case string:
		return thriftBinary, append(binary.AppendUvarint(nil, uint64(len(v))), v...)
	case []any:
		var item byte = thriftStruct
		var body []byte
		for _, x := range v {
			var one []byte
			item, one = encoded(x)
			body = append(body, one...)
		}
		return thriftList, append([]byte{byte(len(v))<<4 | item}, body...)
	case []field:
		last := 0
		for _, f := range v {
			kind, body := encoded(f.value)
			out = append(append(out, byte(f.id-last)<<4|kind), body...)
			last = f.id
		}
		return thriftStruct, append(out, 0)
	}
	panic("no such value")
}

func thrift(all ...field) []byte {
	_, out := encoded(all)
	return out
}

func texts(values ...string) (out []byte) {
	for _, v := range values {
		out = append(binary.LittleEndian.AppendUint32(out, uint32(len(v))), v...)
	}
	return out
}

func defined(packed byte) []byte {
	return []byte{2, 0, 0, 0, 1<<1 | 1, packed}
}

type page struct {
	kind, values, encoding int
	body                   []byte
}

type tiny struct {
	// group puts the column into an optional group, as login in user.
	group    string
	kind     int
	optional bool
	codec    int
	rows     int
	pages    []page
}

func (f tiny) write(t *testing.T) string {
	t.Helper()
	compressor, err := zstd.NewWriter(nil)
	if err != nil {
		t.Fatal(err)
	}
	out := []byte(magic)
	start := len(out)
	for _, p := range f.pages {
		body := p.body
		switch f.codec {
		case zstandard:
			body = compressor.EncodeAll(body, nil)
		case snappyBlock:
			body = snappy.Encode(nil, body)
		}
		detail := []field{{1, p.values}, {2, p.encoding}, {3, rle}}
		id := 5
		if p.kind == dictionaryPage {
			detail, id = detail[:2], 7
		}
		out = append(out, thrift(field{1, p.kind}, field{2, len(p.body)}, field{3, len(body)}, field{id, detail})...)
		out = append(out, body...)
	}
	repetition := required
	if f.optional {
		repetition = optional
	}
	kind := cmp.Or(f.kind, byteArray)
	path, schema := []any{"name"}, []any{[]field{{4, "root"}, {5, 1}}}
	if f.group != "" {
		path, schema = []any{f.group, "name"}, append(schema, []field{{3, optional}, {4, f.group}, {5, 1}})
	}
	meta := []field{{1, kind}, {3, path}, {4, f.codec}, {5, f.rows}, {7, len(out) - start}, {9, start}}
	footer := thrift(
		field{2, append(schema, []field{{1, kind}, {3, repetition}, {4, "name"}})},
		field{3, f.rows},
		field{4, []any{[]field{{1, []any{[]field{{3, meta}}}}, {3, f.rows}}}},
	)
	out = append(out, footer...)
	out = append(binary.LittleEndian.AppendUint32(out, uint32(len(footer))), magic...)
	return stored(t, out)
}

func stored(t *testing.T, content []byte) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func all(file string) ([]string, error) { return named(file, "name") }

func named(file, name string) (out []string, err error) {
	err = Rows(file, []string{name}, func(values []string) error {
		out = append(out, values[0])
		return nil
	})
	return out, err
}

func expect(t *testing.T, f tiny, want ...string) {
	t.Helper()
	name := "name"
	if f.group != "" {
		name = f.group + "." + name
	}
	got, err := named(f.write(t), name)
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %q and %v want %q", got, err, want)
	}
}

func TestAPlainColumnGivesItsTexts(t *testing.T) {
	for _, codec := range []int{uncompressed, snappyBlock, zstandard} {
		expect(t, tiny{codec: codec, rows: 2, pages: []page{{dataPage, 2, plain, texts("a", "bé")}}}, "a", "bé")
	}
}

func TestADictionaryColumnGivesTheTextOfEveryIndex(t *testing.T) {
	packed := []byte{1, 1<<1 | 1, 0b0101}
	run := []byte{1, 2 << 1, 1}
	expect(t, tiny{codec: zstandard, rows: 6, pages: []page{
		{dictionaryPage, 2, plain, texts("x", "y")},
		{dataPage, 4, rleDictionary, packed},
		{dataPage, 2, plainDictionary, run},
	}}, "y", "x", "y", "x", "y", "y")
}

func TestAMissingValueIsEmpty(t *testing.T) {
	expect(t, tiny{optional: true, rows: 3, pages: []page{{dataPage, 3, plain, append(defined(0b101), texts("a", "c")...)}}}, "a", "", "c")
}

func TestAPartOfAGroupIsReadByItsWholeName(t *testing.T) {
	expect(t, tiny{group: "user", codec: snappyBlock, rows: 3, pages: []page{{dataPage, 3, plain, append(defined(0b110), texts("b", "c")...)}}}, "", "b", "c")
	deep := tiny{group: "user", optional: true, rows: 1, pages: []page{{dataPage, 1, plain, texts("a")}}}.write(t)
	if _, err := named(deep, "user.name"); err == nil {
		t.Error("a column with two levels that can be missing was read")
	}
	if _, err := named(deep, "name"); err == nil {
		t.Error("a part of a group was found without the group")
	}
}

func TestWholeNumbersBecomeText(t *testing.T) {
	numbers := func(values ...int64) (out []byte) {
		for _, v := range values {
			out = binary.LittleEndian.AppendUint64(out, uint64(v))
		}
		return out
	}
	expect(t, tiny{kind: wholeNumber, rows: 2, pages: []page{{dataPage, 2, plain, numbers(0, -7)}}}, "0", "-7")
	expect(t, tiny{kind: wholeNumber, rows: 2, pages: []page{
		{dictionaryPage, 1, plain, numbers(12)},
		{dataPage, 2, rleDictionary, []byte{0, 2 << 1}},
	}}, "12", "12")
	short := tiny{kind: wholeNumber, rows: 2, pages: []page{{dataPage, 2, plain, numbers(1)}}}
	if _, err := all(short.write(t)); err == nil {
		t.Error("a page without its last number was accepted")
	}
}

func TestSeveralPagesFollowEachOther(t *testing.T) {
	expect(t, tiny{rows: 3, pages: []page{{dataPage, 2, plain, texts("a", "b")}, {dataPage, 1, plain, texts("c")}}}, "a", "b", "c")
}

func TestADamagedFileIsRefusedWithoutAPanic(t *testing.T) {
	file := tiny{optional: true, codec: zstandard, rows: 2, pages: []page{
		{dictionaryPage, 1, plain, texts("x")},
		{dataPage, 2, rleDictionary, append(defined(0b11), 0, 2<<1)},
	}}.write(t)
	good, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for length := range len(good) {
		if _, err := all(stored(t, good[:length])); err == nil {
			t.Errorf("a file cut at %d was accepted", length)
		}
	}
	for at := range good {
		for _, value := range []byte{0, 1, 0x7f, 0xff} {
			broken := slices.Clone(good)
			broken[at] = value
			_, _ = all(stored(t, broken))
		}
	}
}

func TestWhatIsNotSupportedIsRefusedByName(t *testing.T) {
	body := texts("a")
	for want, f := range map[string]tiny{
		"codec 2":     {codec: 2, rows: 1, pages: []page{{dataPage, 1, plain, body}}},
		"page type 3": {rows: 1, pages: []page{{3, 1, plain, body}}},
		"encoding 5":  {rows: 1, pages: []page{{dataPage, 1, 5, body}}},
	} {
		if _, err := all(f.write(t)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v want %s", err, want)
		}
	}
	if err := Rows(tiny{rows: 1, pages: []page{{dataPage, 1, plain, body}}}.write(t), []string{"other"}, nil); err == nil {
		t.Error("a column that is not there was read")
	}
}
