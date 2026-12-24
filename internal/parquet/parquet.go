// Package parquet reads text and whole numbers from the columns of Parquet files, one row group at a time.
package parquet

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/klauspost/compress/snappy"
	"github.com/klauspost/compress/zstd"
)

const (
	magic = "PAR1"

	wholeNumber = 2
	byteArray   = 6

	uncompressed = 0
	snappyBlock  = 1
	zstandard    = 6

	required = 0
	optional = 1
	repeated = 2

	dataPage       = 0
	dictionaryPage = 2

	plain           = 0
	plainDictionary = 2
	rle             = 3
	rleDictionary   = 8

	mostBytes = 1 << 30
	mostRows  = 1 << 24
)

var errDamaged = errors.New("the file is damaged")

type column struct {
	name string
	kind int64
	// levels counts the parts of the name that can be missing; listed says that one of them can occur several times.
	levels int
	listed bool
}

type reader struct {
	file *os.File
	size int64
	zstd *zstd.Decoder
}

// Rows calls row with the named columns of every row in order; a missing value is empty, and user.login is a part of user.
// The slice is used again for the next row.
func Rows(file string, columns []string, row func(values []string) error) (err error) {
	f, err := os.OpenInRoot(filepath.Dir(file), filepath.Base(file))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	decoder, err := zstd.NewReader(nil, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(mostBytes))
	if err != nil {
		return err
	}
	defer decoder.Close()
	r := reader{file: f, size: info.Size(), zstd: decoder}
	if err := r.rows(columns, row); err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	return nil
}

func (r reader) rows(names []string, row func([]string) error) error {
	meta, err := r.footer()
	if err != nil {
		return err
	}
	columns, err := chosen(meta.list(2), names)
	if err != nil {
		return err
	}
	total := int64(0)
	values := make([]string, len(columns))
	for _, item := range meta.list(4) {
		group, _ := item.(fields)
		count := group.number(3)
		if count < 0 || count > mostRows {
			return errDamaged
		}
		read := make([][]string, len(columns))
		for i, c := range columns {
			if read[i], err = r.column(group, c, int(count)); err != nil {
				return fmt.Errorf("column %s: %w", c.name, err)
			}
		}
		for at := range int(count) {
			for i := range columns {
				values[i] = read[i][at]
			}
			if err := row(values); err != nil {
				return err
			}
		}
		total += count
	}
	if total != meta.number(3) {
		return errDamaged
	}
	return nil
}

func (r reader) footer() (fields, error) {
	const tail = 4 + len(magic)
	if r.size < int64(len(magic)+tail) {
		return nil, errors.New("not a Parquet file")
	}
	end, err := r.at(r.size-int64(tail), int64(tail))
	if err != nil {
		return nil, err
	}
	head, err := r.at(0, int64(len(magic)))
	if err != nil {
		return nil, err
	}
	if string(end[4:]) != magic || string(head) != magic {
		return nil, errors.New("not a Parquet file")
	}
	length := int64(binary.LittleEndian.Uint32(end))
	raw, err := r.at(r.size-int64(tail)-length, length)
	if err != nil {
		return nil, err
	}
	meta, _, err := structure(raw)
	return meta, err
}

func (r reader) at(offset, length int64) ([]byte, error) {
	if offset < 0 || length < 0 || length > mostBytes || offset > r.size-length {
		return nil, errDamaged
	}
	out := make([]byte, length)
	if _, err := r.file.ReadAt(out, offset); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return out, nil
}

func chosen(schema []any, names []string) ([]column, error) {
	all, err := leaves(schema)
	if err != nil {
		return nil, err
	}
	out := make([]column, len(names))
	for i, name := range names {
		at := slices.IndexFunc(all, func(c column) bool { return c.name == name })
		if at < 0 {
			return nil, fmt.Errorf("there is no column %s", name)
		}
		out[i] = all[at]
		if c := all[at]; c.listed || c.levels > 1 || (c.kind != byteArray && c.kind != wholeNumber) {
			return nil, fmt.Errorf("column %s is a list, or it holds neither text nor whole numbers", name)
		}
	}
	return out, nil
}

func leaves(schema []any) (out []column, err error) {
	next := 0
	var walk func(above column, depth int) error
	walk = func(above column, depth int) error {
		if next == len(schema) || depth > deepest {
			return errDamaged
		}
		node, _ := schema[next].(fields)
		next++
		here := column{name: above.name + node.text(4), kind: node.number(1), levels: above.levels, listed: above.listed}
		switch node.number(3) {
		case optional:
			here.levels++
		case repeated:
			here.listed = true
		}
		parts := node.number(5)
		if parts == 0 {
			out = append(out, here)
			return nil
		}
		here.name += "."
		if depth == 0 {
			here = column{}
		}
		for range parts {
			if err := walk(here, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(column{}, 0); err != nil {
		return nil, err
	}
	if next != len(schema) {
		return nil, errDamaged
	}
	return out, nil
}

func (r reader) column(group fields, c column, rows int) ([]string, error) {
	meta, err := chunk(group, c.name)
	if err != nil {
		return nil, err
	}
	codec := meta.number(4)
	if codec != uncompressed && codec != snappyBlock && codec != zstandard {
		return nil, fmt.Errorf("codec %d is not supported", codec)
	}
	if meta.number(1) != c.kind || meta.number(5) != int64(rows) {
		return nil, errDamaged
	}
	start := meta.number(9)
	if dictionary := meta.number(11); dictionary > 0 && dictionary < start {
		start = dictionary
	}
	raw, err := r.at(start, meta.number(7))
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, rows)
	var dictionary []string
	for len(out) < rows {
		header, used, err := structure(raw)
		if err != nil {
			return nil, err
		}
		raw = raw[used:]
		size := header.number(3)
		if size < 0 || size > int64(len(raw)) {
			return nil, errDamaged
		}
		kind := header.number(1)
		if kind != dataPage && kind != dictionaryPage {
			return nil, fmt.Errorf("page type %d is not supported", kind)
		}
		page, err := r.unpacked(raw[:size], codec, header.number(2))
		if err != nil {
			return nil, err
		}
		raw = raw[size:]
		if kind == dictionaryPage {
			dictionary, err = dictionaryValues(header.child(7), page, c.kind)
		} else {
			out, err = appendPage(out, header.child(5), page, dictionary, c, rows-len(out))
		}
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func chunk(group fields, name string) (fields, error) {
	for _, item := range group.list(1) {
		c, _ := item.(fields)
		meta := c.child(3)
		path := ""
		for _, item := range meta.list(3) {
			part, _ := item.([]byte)
			path += "." + string(part)
		}
		if path == "."+name {
			if c.text(1) != "" {
				return nil, errors.New("data in another file is not supported")
			}
			return meta, nil
		}
	}
	return nil, errDamaged
}

func (r reader) unpacked(data []byte, codec, size int64) ([]byte, error) {
	if size < 0 || size > mostBytes {
		return nil, errDamaged
	}
	var err error
	switch codec {
	case zstandard:
		data, err = r.zstd.DecodeAll(data, nil)
	case snappyBlock:
		if length, bad := snappy.DecodedLen(data); bad != nil || int64(length) != size {
			return nil, errDamaged
		}
		data, err = snappy.Decode(nil, data)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errDamaged, err)
	}
	if int64(len(data)) != size {
		return nil, errDamaged
	}
	return data, nil
}

func dictionaryValues(header fields, page []byte, kind int64) ([]string, error) {
	if e := header.number(2); e != plain && e != plainDictionary {
		return nil, fmt.Errorf("dictionary encoding %d is not supported", e)
	}
	count := header.number(1)
	if count < 0 || count > int64(len(page))/4 {
		return nil, errDamaged
	}
	return plainValues(page, int(count), kind)
}

func plainValues(data []byte, count int, kind int64) ([]string, error) {
	out := make([]string, count)
	if kind == wholeNumber {
		values := make([]int64, count)
		if _, err := binary.Decode(data, binary.LittleEndian, values); err != nil {
			return nil, errDamaged
		}
		for i, value := range values {
			out[i] = strconv.FormatInt(value, 10)
		}
		return out, nil
	}
	for i := range out {
		if len(data) < 4 {
			return nil, errDamaged
		}
		length := binary.LittleEndian.Uint32(data)
		data = data[4:]
		if uint64(length) > uint64(len(data)) {
			return nil, errDamaged
		}
		out[i], data = string(data[:length]), data[length:]
	}
	return out, nil
}

func appendPage(out []string, header fields, page []byte, dictionary []string, c column, most int) ([]string, error) {
	count := header.number(1)
	if count <= 0 || count > int64(most) {
		return nil, errDamaged
	}
	present, defined := []uint32(nil), int(count)
	if c.levels > 0 {
		var err error
		if present, page, err = levels(header, page, int(count)); err != nil {
			return nil, err
		}
		defined = 0
		for _, level := range present {
			defined += int(level)
		}
	}
	values, err := pageValues(header.number(2), page, dictionary, defined, c.kind)
	if err != nil {
		return nil, err
	}
	if present == nil {
		return append(out, values...), nil
	}
	for _, level := range present {
		if level == 0 {
			out = append(out, "")
			continue
		}
		out, values = append(out, values[0]), values[1:]
	}
	return out, nil
}

func levels(header fields, page []byte, count int) (present []uint32, rest []byte, err error) {
	if e := header.number(3); e != rle {
		return nil, nil, fmt.Errorf("level encoding %d is not supported", e)
	}
	if len(page) < 4 {
		return nil, nil, errDamaged
	}
	length := binary.LittleEndian.Uint32(page)
	page = page[4:]
	if uint64(length) > uint64(len(page)) {
		return nil, nil, errDamaged
	}
	present, err = hybrid(page[:length], 1, count)
	return present, page[length:], err
}

func pageValues(encoding int64, data []byte, dictionary []string, count int, kind int64) ([]string, error) {
	switch encoding {
	case plain:
		return plainValues(data, count, kind)
	case plainDictionary, rleDictionary:
		if count == 0 {
			return nil, nil
		}
		if len(data) == 0 {
			return nil, errDamaged
		}
		indexes, err := hybrid(data[1:], int(data[0]), count)
		if err != nil {
			return nil, err
		}
		out := make([]string, count)
		for i, index := range indexes {
			if uint64(index) >= uint64(len(dictionary)) {
				return nil, errDamaged
			}
			out[i] = dictionary[index]
		}
		return out, nil
	}
	return nil, fmt.Errorf("encoding %d is not supported", encoding)
}

func hybrid(data []byte, width, count int) ([]uint32, error) {
	if width < 0 || width > 32 {
		return nil, errDamaged
	}
	out := make([]uint32, 0, count)
	for len(out) < count {
		header, used := binary.Uvarint(data)
		if used <= 0 || header>>1 == 0 || header>>1 > mostRows {
			return nil, errDamaged
		}
		data = data[used:]
		run := int(header >> 1)
		if header&1 == 1 {
			size := run * width
			if size > len(data) {
				return nil, errDamaged
			}
			for i := range min(run*8, count-len(out)) {
				out = append(out, bits(data[:size], i*width, width))
			}
			data = data[size:]
			continue
		}
		size := (width + 7) / 8
		if size > len(data) {
			return nil, errDamaged
		}
		value := uint32(0)
		for i := range size {
			value |= uint32(data[i]) << (8 * i)
		}
		data = data[size:]
		for range min(run, count-len(out)) {
			out = append(out, value)
		}
	}
	return out, nil
}

func bits(data []byte, from, width int) uint32 {
	value := uint32(0)
	for i := range width {
		at := from + i
		value |= uint32(data[at/8]>>(at%8)&1) << i
	}
	return value
}

const (
	thriftTrue   = 1
	thriftFalse  = 2
	thriftByte   = 3
	thriftI16    = 4
	thriftI32    = 5
	thriftI64    = 6
	thriftDouble = 7
	thriftBinary = 8
	thriftList   = 9
	thriftSet    = 10
	thriftStruct = 12

	deepest = 16
)

type fields map[int64]any

func (f fields) number(id int64) int64 {
	v, _ := f[id].(int64)
	return v
}

func (f fields) text(id int64) string {
	v, _ := f[id].([]byte)
	return string(v)
}

func (f fields) list(id int64) []any {
	v, _ := f[id].([]any)
	return v
}

func (f fields) child(id int64) fields {
	v, _ := f[id].(fields)
	return v
}

type compact struct {
	data   []byte
	at     int
	broken bool
}

func structure(data []byte) (out fields, used int, err error) {
	c := &compact{data: data}
	out = c.structure(0)
	if c.broken {
		return nil, 0, errDamaged
	}
	return out, c.at, nil
}

func (c *compact) next() byte {
	if c.broken || c.at >= len(c.data) {
		c.broken = true
		return 0
	}
	c.at++
	return c.data[c.at-1]
}

func (c *compact) unsigned() uint64 {
	value, used := binary.Uvarint(c.data[c.at:])
	if used <= 0 {
		c.broken = true
		return 0
	}
	c.at += used
	return value
}

func (c *compact) signed() int64 {
	v, used := binary.Varint(c.data[c.at:])
	if used <= 0 {
		c.broken = true
		return 0
	}
	c.at += used
	return v
}

func (c *compact) length(n uint64) int {
	if c.broken || n > math.MaxInt32 || int(n) > len(c.data)-c.at {
		c.broken = true
		return 0
	}
	return int(n)
}

func (c *compact) skip(n int) []byte {
	c.at += n
	return c.data[c.at-n : c.at]
}

func (c *compact) structure(depth int) fields {
	out := fields{}
	for id := int64(0); !c.broken; {
		head := c.next()
		if head == 0 {
			break
		}
		if delta := int64(head >> 4); delta > 0 {
			id += delta
		} else {
			id = c.signed()
		}
		switch kind := head & 0x0f; kind {
		case thriftTrue, thriftFalse:
			out[id] = kind == thriftTrue
		default:
			out[id] = c.value(kind, depth)
		}
	}
	return out
}

func (c *compact) value(kind byte, depth int) any {
	if depth > deepest {
		c.broken = true
		return nil
	}
	switch kind {
	case thriftTrue, thriftFalse, thriftByte:
		return c.next() == thriftTrue
	case thriftI16, thriftI32, thriftI64:
		return c.signed()
	case thriftDouble:
		return c.skip(c.length(8))
	case thriftBinary:
		return c.skip(c.length(c.unsigned()))
	case thriftList, thriftSet:
		return c.items(depth + 1)
	case thriftStruct:
		return c.structure(depth + 1)
	}
	c.broken = true
	return nil
}

func (c *compact) items(depth int) []any {
	head := c.next()
	count := uint64(head >> 4)
	if count == 15 {
		count = c.unsigned()
	}
	size := c.length(count)
	out := make([]any, 0, size)
	for range size {
		out = append(out, c.value(head&0x0f, depth))
	}
	return out
}
