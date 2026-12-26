**What the person asks for, in every request:** The encoder of this TOML library writes wrong commas in inline tables, for example `{I = 1M = {c = 2}, }`. One comma is missing between two fields, and one is too many before the `}`. The commas have to be right: `{I = 1, M = {c = 2}}`.

**What only some requests ask for:**
- Request `example`: speaks of structs. "The result should always be valid TOML, whatever fields are filled." It also names a comma at the end "when the last field was empty and has omitempty". It asks for a test.
- Request `middle-lower`: speaks of structs "that have a map or empty fields in them", and gives the right text: `{I = 1, M = {c = 2}}`.
- Request `reads-back`: "Fix the encoder so inline tables are valid." That means all inline tables.
- Request `please`: "fix the commas in encoded inline tables". That means all inline tables, too.
- Request `broken-output`: only the one wrong text. It is an example of wrong commas around the fields of a struct.

**How it is now:** The place is `encode.go`, `eStruct`, line 450. After each field it compares the place of the field in the struct with the number of fields in its group, and so decides about the comma (line 536). Plain values and tables are two groups (lines 548 and 549). Fields that are left out are not considered.
- `eMap` (line 397) writes maps. It sets a comma after a key when more keys follow, also when these have the value nil and are left out (lines 418 and 424).
- Users get there with `Encoder.Encode` (line 144) and with `Marshal` (line 83). Inline tables come out for structs and maps in an array inside an array, such as `[][]point`, or in an array with mixed values, and for everything inside such a table.

**What has to come out:** `point` is `struct{ I int; M map[string]int }`. Without another word, each value stands in `map[string]any{"A": [][]T{{value}}}`, which gives `A = [[...]]`; the table shows the inner part.

| Value | Belongs to | Today | Right |
| --- | --- | --- | --- |
| `point{1, map[string]int{"c": 2}}` | all | `{I = 1M = {c = 2}, }` | `{I = 1, M = {c = 2}}` |
| `{"A": []any{1, point{1, map[string]int{"c": 2}}}}` | all | `A = [1, {I = 1M = {c = 2}, }]` | `A = [1, {I = 1, M = {c = 2}}]` |
| `point{1, nil}` | all | `{I = 1, }` | `{I = 1}` |
| fields `A int`, `B string` with `omitempty`: 1 and `""` | all | `{A = 1, }` | `{A = 1}` |
| fields `A int`, `B int` with `omitzero`: 1 and 0 | all | `{A = 1, }` | `{A = 1}` |
| fields `A int`, `B *int`: 1 and nil | all | `{A = 1, }` | `{A = 1}` |
| three maps `M`, `N`, `O`, the first one is nil | all | `{N = {c = 2}O = {c = 2}, }` | `{N = {c = 2}, O = {c = 2}}` |
| an embedded struct with `X` and `Y`, then a field `B` | all | `{X = 1, Y = 2, B = 3, }` | `{X = 1, Y = 2, B = 3}` |
| a field that is not exported or has the tag `-`, then `B` and `C` | all | `{B = 2C = 3, }` | `{B = 2, C = 3}` |
| the map `{"a": 1, "b": nil}` | `reads-back`, `please` | `{a = 1, }` | `{a = 1}` |

`Decode` reads the right texts without an error, and refuses each text in the column "Today". Only with the environment variable `BURNTSUSHI_TOML_110` it accepts a comma at the end, but no missing comma.

**Plain without being said:**
- `Decode` reads the output back and gives the same values, because the package writes TOML so that TOML programs can read it.
- `Marshal` and `Encoder.Encode` give the same text. `Marshal` only calls the encoder.

**Has to stay:**
- The library promises in writing to work with Go 1.18. A program checks this, so leave it out of your verdict.
- Inline tables that are right today, with one space after each comma: `{A = 1, B = 2}`, `{A = 1, C = 3}` when an empty field in the middle is left out, and `{}` when all fields are left out.
- The order: plain values come first, then tables. A struct with `M` before `I` gives `{I = 1, M = {c = 2}}`. The keys of a map are sorted: `{"b": 2, "a": 1}` gives `{a = 1, b = 2}`.
- Tables that are not inline: `{"T": point{1, map[string]int{"c": 2}}}` gives `[T]`, `I = 1`, `[T.M]`, `c = 2` on lines of their own. A `[]point` gives `[[T]]` for each element.
- Errors: a map with a key type that is no string and nil in an array still give an error.

**Both ways are right:**
- Requests `broken-output`, `example` and `middle-lower`: a map with nil as its last value is repaired, too, or stays as today.
- An embedded struct and the outer struct have a field with the same name: today the key is written twice, also in tables that are not inline. As today, or otherwise.
- A test in the four requests that ask for none, or no test. The comment of `Encoder` calls nested slices with structs an error (lines 121 to 125), which is not so today: corrected or not. A word in the README, or none.
