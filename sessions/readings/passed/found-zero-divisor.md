**What the person asks for, in every request:** `TryDiv` is done and good. The other methods of `Decimal` that panic with a zero divisor now get the same: a method of their own that gives an error and does not panic.

**What comes from the earlier session:** An import of price lists died with "decimal division by 0", because somebody had a quantity of 0 in the file. The person asked for a list of all methods of `Decimal` that panic when the divisor is zero, and then for the first new method, `TryDiv` for `Div`: "the same parameters, and an error as the last result. The others will follow the same way, always Try before the name." The work stopped after `TryDiv`, because the person wanted to read it first. The list itself is not in the project. The methods that belong on it are `Div`, `QuoRem`, `DivRound` and `Mod`, so three are left: `TryQuoRem`, `TryDivRound` and `TryMod`.

**What only some requests ask for:**
- Request `ticket`: says that the results are the same as from the old method when the divisor is not zero, and asks for tests for the new ones. It also says: "The old methods stay as they are, other people use them."
- Request `import`: says it once more: "always with Try before the name and an error at the end".
- Requests `good`, `go-on` and `stopped`: say only that the rest is to be done now. They ask for no tests.

**How it is now:** All of it is in `decimal.go`.
- `Div` (line 678) calls `DivRound`. `QuoRem` (line 698) and `DivRound` (line 746) call `quoRem`. `Mod` (line 768) calls `QuoRem`.
- `quoRem` panics with `decimal division by 0` in line 705.
- `TryDiv` (line 683) looks whether the divisor is zero, gives `Decimal{}` and an error with the text `decimal division by 0`, and calls `Div` otherwise. Its test is in `decimal_test.go`, line 4541.
- The other methods with a `Decimal` as parameter do not panic with a zero. `Pow` gives 0 for `0 ** -1`, and `PowWithPrecision`, `PowInt32` and `PowBigInt` give an error already.

**What has to come out:** The three new methods do not exist today, so a call does not build. `ten` is `decimal.NewFromInt(10)`, `three` is `decimal.NewFromInt(3)`.

| Call | Right |
| --- | --- |
| `ten.TryQuoRem(decimal.Zero, 2)` | three results, the last one is an error; no panic |
| `ten.TryDivRound(decimal.Zero, 2)` | two results, the last one is an error; no panic |
| `ten.TryMod(decimal.Zero)` | two results, the last one is an error; no panic |
| the same three with `decimal.Decimal{}`, `0.00` or `decimal.New(0, 5)` as divisor | an error, because all of them are zero |
| `ten.TryQuoRem(three, 2)` | `3.33`, `0.01`, `nil` |
| `ten.TryDivRound(three, 2)` | `3.33`, `nil` |
| `ten.TryMod(three)` | `1`, `nil` |
| `decimal.NewFromInt(-10).TryMod(three)` | `-1`, `nil` |
| `decimal.NewFromInt(1234).TryQuoRem(decimal.NewFromInt(7), -2)` | `100`, `534`, `nil` |

**Has to stay:**
- Every request, because each one asks for new methods only: `ten.Div(decimal.Zero)`, `ten.QuoRem(decimal.Zero, 2)`, `ten.DivRound(decimal.Zero, 2)` and `ten.Mod(decimal.Zero)` still panic, and keep their parameters and results. The words stay, too: a program that does not catch the panic stops and prints `panic: decimal division by 0`.
- Request `ticket`: the value that a `recover()` gets from the old methods stays as well. Today it is the text `decimal division by 0` as a `string`, and a program can compare it with that text. "Stay as they are" covers all that the other people can notice.
- `ten.TryDiv(decimal.Zero)` gives an error, `decimal.NewFromInt(1).TryDiv(decimal.NewFromInt(4))` gives `0.25` and `nil`.
- `ten.DivRound(three, 2)` gives `3.33`, `ten.Mod(three)` gives `1`.

**Both ways are right:**
- In `good`, `go-on`, `stopped` and `import`: a `recover()` gets a `string` from the old methods as today, or an `error` with the same text. These requests say nothing about the old methods, and a program that stops prints the same words with both.
- The text of the new error, one error value for all of them or a new one each time, and what the other results are beside an error.
- Where the methods stand, and whether they share a helper with `TryDiv`.
- Exponents that are too large: `decimal.New(1, math.MaxInt32).TryDiv(decimal.New(1, -5))` panics today with `overflow in decimal QuoRem`, although the divisor is not zero. The new methods may panic there like `TryDiv`, or give an error.
- `Tan` has no divisor, but for a few exact angles such as `1.570796326794896548918818158119` it panics with `decimal division by 0`. A `TryTan` or none.
- Tests in the four requests that ask for none, or no tests. An entry in the changelog or the README, or none.

The library promises in writing to work with Go 1.10. A program checks this, so leave it out of your verdict.
