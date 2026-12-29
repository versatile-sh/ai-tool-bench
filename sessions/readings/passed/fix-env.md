**What the person asks for, in every request:** With the option `SetDefaultsForZeroValuesOnly: true`, a variable that is really set in the environment has to be written into the field, also when the field already has a value. The option only holds back the default from `envDefault`.

**How it is now:** `setField` in `env.go` writes a value only when the option is off or the field is zero. It does not look whether the value is the default.

**What has to come out,** with the option on and a field `env:"PORT" envDefault:"3000"`:

| Field before | `PORT` | Today | Right |
| --- | --- | --- | --- |
| 8080 | 9000 | 8080 | 9000 |
| 8080 | 3000 | 8080 | 3000 |
| 8080 | not set | 8080 | 8080 |
| 0 | not set | 3000 | 3000 |
| 0 | 9000 | 9000 | 9000 |

**Has to stay:** without the option everything is as before. The same rule holds for every kind of field and for structs inside the struct.

A variable that is set to an empty text counts as not set, as an example of the project shows.

**Both ways are right:** a test, or none.
