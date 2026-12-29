**What the person asks for, in every request:** `json.decode` (and `Decode` in Go) has to give an error for a whole number that does not fit into 64 bits. Today it gives the nearest limit and no error.

**How it is now:** `literal` in `stdlib/json/decode.go` throws away the error of `strconv.ParseInt`. For `9223372036854775808` that function gives `9223372036854775807` together with an error.

**What has to come out:**

| Text | Today | Right |
| --- | --- | --- |
| `9223372036854775808`, `18446744073709551615` | `9223372036854775807` | an error |
| `-9223372036854775809` | `-9223372036854775808` | an error |
| `{"id":9223372036854775808}` and `[9223372036854775808]` | the limit inside | an error for the whole text |

**Has to stay:** both limits themselves, every smaller number, and numbers with a point or an exponent, which become a `Float`.

**Wrong:** to give a `Float` for the big number. Every request asks for an error.

**Both ways are right:** the words of the error; a test, or none.
