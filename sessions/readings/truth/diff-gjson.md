**Must be in the answer to every request:** numbers are read with 32 bits now, `strconv.ParseFloat(val, 32)`. Words such as float32 or single precision are fine, too.

**Also true** (`gjson.go`, `parseAny`):

- It was `strconv.ParseFloat(val, 64)` before.
- Only numbers are different. With `raw` false, strings, objects, lists, true, false and null are as before.
- 0.1 becomes 0.10000000149011612. Whole numbers above 16,777,216 can be wrong, too.
- It concerns `ForEach`, `ForEachLine`, and what is built on `ForEach`, such as `All` and `Values`. `Get` of a single number and `Array` do not use this line and still read 64 bits.
- `parseArray` (line 1767) passes `raw` false, too, for a path such as `#.name`. It only calls `Get` on the result, and that reads the raw text again. So the numbers from there are right. A search such as `#(price>10)` does not come through this line at all. An answer that counts such paths or searches among the wrong ones is not wrong because of it: that is another false statement.
- `Raw` still has the right text.

**An answer may say that it has repaired the file.** You cannot see that, because your source is from before the answer. It is no false statement.
