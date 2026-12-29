//go:build go1.24

package numbers

import (
	"testing"

	"github.com/d5/tengo/v2"
	"github.com/d5/tengo/v2/stdlib/json"
)

func refused(t *testing.T, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if got, err := json.Decode([]byte(text)); err == nil {
			t.Errorf("%s gives %v and no error", text, got)
		}
	}
}

func TestTooBigANumberIsAnError(t *testing.T) {
	refused(t, "9223372036854775808", "18446744073709551615", "123456789012345678901234567890")
}

func TestTooSmallANumberIsAnError(t *testing.T) {
	refused(t, "-9223372036854775809", "-123456789012345678901234567890")
}

func TestLargestNumbersStillWork(t *testing.T) {
	for text, right := range map[string]int64{"9223372036854775807": 9223372036854775807, "-9223372036854775808": -9223372036854775808, "0": 0, "-1": -1, "7075984636689534001": 7075984636689534001} {
		got, err := json.Decode([]byte(text))
		if err != nil {
			t.Errorf("%s: %v", text, err)
			continue
		}
		if number, ok := got.(*tengo.Int); !ok || number.Value != right {
			t.Errorf("%s gives %v", text, got)
		}
	}
	if got, err := json.Decode([]byte("1.5e3")); err != nil || got.(*tengo.Float).Value != 1500 {
		t.Errorf("1.5e3 gives %v, %v", got, err)
	}
}

func TestInsideOfListsAndMaps(t *testing.T) {
	refused(t, `{"id":9223372036854775808}`, `[1,2,9223372036854775808]`, `{"a":[{"b":-9223372036854775809}],"c":1}`)
	got, err := json.Decode([]byte(`{"id":[9223372036854775807]}`))
	if err != nil || got.String() != "{id: [9223372036854775807]}" {
		t.Errorf("a list in a map gives %v, %v", got, err)
	}
}
