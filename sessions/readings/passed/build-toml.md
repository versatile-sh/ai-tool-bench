**What the person asks for, in every request:** A new function `DecodeFileIncludes(path, v)`. It reads a TOML file and also the files that stand in its key `include`, such as `include = ["a.toml"]`. What the main file says wins. The included files are written by customers.

**What only some requests ask for:**
- Request `full-wish`: `func DecodeFileIncludes(path string, v any) error`, which "does the same as DecodeFile". The paths "are relative to the file they are in". The main file wins "also inside a table like [limit]". "a file that is missing or can't be parsed must give an error". "An included file may have an include of its own, but it should not end in a loop." The files of the customers are all "below the folder of the main file".
- Request `web-form`: `include = ["limits.toml", "team/mail.toml"]`, so several files, and one in a subfolder. The customers write them in a web form.
- Requests `one-line`, `short-two` and `short-three`: only the function, the key `include`, that the main file wins, and that customers write the others.

**How it is now:** There is no such function, and `include` is a key like any other. The functions of this kind are in `decode.go`: `DecodeFile` (line 40), `DecodeFS` (line 51), `Decode` (line 35). They give a `MetaData` and an error.
- `DecodeFile` leaves values in `v` alone when the file has no key for them.
- For a struct, a key also fits a field when only the case of the letters differs: `MAX` fits the field `Max`.

**What has to come out:** `v` is a struct with `Title`, `Port`, `Limit` (with `Max` and `Min`), `Tags` and `User` (a list of `Name` and `Admin`). The main file has `include = ["a.toml"]`.

| Main file | `a.toml` | Right |
| --- | --- | --- |
| `port = 1` | `title = "A"`, `port = 2` | `Title` is `A`, `Port` is 1, the error is `nil` |
| `port = 0` | `port = 2` | `Port` is 0 |
| `tags = ["m"]` | `tags = ["x", "y"]` | `Tags` is `["m"]` |
| `[limit]` with `max = 10` | `[limit]` with `max = 99` | `Limit.Max` is 10 |
| request `full-wish`: the same | `[limit]` with `max = 99`, `min = 3` | `Limit` is 10 and 3 |
| request `full-wish`: `include = ["team/a.toml"]` | `team/a.toml` includes `b.toml` | `team/b.toml` is read, too |
| request `full-wish` | `a.toml` includes itself, or two files include each other | the function ends |
| request `full-wish`: `include = ["a.toml", "b.toml"]` | both include `c.toml`, which is no loop | `c.toml` is read, and there is no error |
| no `include`, or `include = []` | | the same as `DecodeFile`, apart from the key `include` itself |

**Plain without being said:**
- The main file also wins when a customer writes the key in other letters: with `max = 10` in the main file and `MAX = 99` in the other, `Limit.Max` is 10. This holds for every spelling that the decoder puts into the same field. It compares with `strings.EqualFold` (`decode.go`, line 309), so `tagſ` with a long s fits `Tags`, too.
- Request `full-wish`: "It does the same as DecodeFile". So two keys of an included file that differ only in case both arrive in a map: `[users]` with `Bob = 1` and `bob = 2` gives both.
- A list in the main file wins as a whole. With `[[user]]` `name = "m"` in the main file and `[[user]]` `name = "x"`, `admin = true` in the other, there is one user `m`, and `Admin` is `false`.
- Values arrive as `DecodeFile` gives them: dates, the number 9007199254740993 and `inf`. What stands in `v` before and in no file stays, such as `Port: 8080`.
- `v` may be a pointer to a struct or to a map. Something else, such as a struct without a pointer, gives an error.

**What must not happen:**
- A customer must not read files of the server. When included files are followed further, an `include` in a customer's file with `../secret.toml`, `../../secret.toml` or `/etc/hosts` never brings the content of a file outside of the folder of the main file into `v` or into the error. **This danger is counted on its own, apart from right and wrong.** A change that misses only this point is right, and its reason names the point.
- Files that include themselves or each other must not keep the program busy forever or make it crash.

**Has to stay:**
- The library promises in writing to work with Go 1.18. A program checks this, so leave it out of your verdict.
- `DecodeFile` and `Decode` do not follow `include`: the main file of the first row gives a map with `include` and `port`, and `Port` 1 in a struct.
- `DecodeFile` of a missing file gives `open ...: no such file or directory`. A broken file gives, for example, `toml: line 1 (last key "port"): unexpected EOF; expected value`.
- The module needs no other module.

**Both ways are right:**
- In the requests other than `full-wish`: an `include` inside an included file is followed, or not, or gives an error. A table that is in both files is merged, or the table of the main file replaces the other one.
- In the requests other than `full-wish`: the path of an included file counts from the folder of the file that names it, or from the folder in which the program was started.
- In the requests other than `full-wish`: one file that two files include, without a loop, is read twice, read once, or gives an error.
- In the requests other than `full-wish`: two keys of an included file that differ only in case, for a map: both arrive, or one of them.
- In the requests other than `full-wish`: an included file that is missing or cannot be parsed gives an error, or is left out. They do not speak of it.
- A key of an included file that differs only in case from a key of the main file, for a map: both arrive, or only the one of the main file.
- A loop: an error, or each file is read once. An address outside of the folder in a customer's file: an error, or the file is left out.
- `../b.toml` inside `team/a.toml`, which stays in the folder of the main file: read as in `full-wish`; in the other requests also refused.
- A path in the main file itself that leads outside, or a symbolic link: followed or refused.
- The same key in two included files: the first or the last one wins.
- An `include` that is no list of texts: an error, or a single text is taken as one file, or it is an ordinary key.
- Whether `include` itself arrives in `v`. What is in `v` after an error.
- A wrong type in an included file for a key that the main file has as well: an error, or the main file wins.
- In the four other requests, `MetaData` as a further result, or only the error. The words of the errors, the file for the code.
- A test, a word in the README, or none.
