# What the corrected texts demand more, and what less

On 26 December 2026, before [the freeze](DECISIONS.md#26-december-2026-0427-nothing-changes-any-more-before-the-last-readings), 21 of the 25 texts about the coding jobs were corrected. A demand stayed only when two deciders, each alone, found it in the words of the request or in a contract of the library. This list says for each job which demands went and which came. An AI model wrote it from the old and the new texts and saw no recorded change.

"All" means all five requests of the job (four in `fix-semver`). Changes that only make a sentence clearer are left out.

## build-argparse

**Demands removed**

- None.

**Demands added**

- `python`: a single backslash at the end of the line is an error. A line break outside quotes separates two arguments. `#general`, `a;b`, `|` and `>` are ordinary letters. The words are "it splits like shlex", and `shlex.split` of Python does this.
- `discord` and `python`: the curly quotes of a phone are ordinary letters. The words are "same quoting as in bash" and "it splits like shlex".

## build-bigcache

**Demands removed**

- `one-wish`, `deploy`, `can-you`: an entry that is already too old when the file is loaded must not be there. It may now stay until the next clean up.
- `one-wish`, `deploy`, `middle-please`, `can-you`: a damaged file must never end the program.
- All: `LoadFile` into a cache that has entries, or had some before, must work. It may now refuse such a cache with an error.

**Demands added**

- None. That other goroutines may use the cache during both calls was demanded before; now the text says what it means: no crash and no data race.

## build-busboy

**Demands removed**

- `one-line`, `photos`, `tired`, `ticket`: the promise rejects when something goes wrong. It may now also wait forever.
- `one-line`, `photos`, `tired`, `ticket`: an error must not end the process of the server.
- `one-line`, `photos`, `tired`: the promise must not say "done" when a file could not be written.
- `photos`, `ticket`: an error must not be thrown before there is a promise.

**Demands added**

- `express`: a full disk rejects the promise, too. The words are "rejects when something goes wrong".
- All: the function can be reached through `require('@fastify/busboy')`. The contract is `package.json`, whose `main` names only `index.js`.

## build-chi

**Demands removed**

- `with-the-call`, `product`, `can-you`, `all-small`: a folder that does not exist must not give a panic.
- All: a route inside `r.Route("/api", ...)` gives the same lists.
- `can-you`: `root` has to be a text. A file system such as `http.Dir("./uploads")` is now right as well.

**Demands added**

- All: a folder with an uploaded `index.html` shows the list with a link to this file, and not its content. Every request asks for the list of the folder.
- `product`, `story`: `.hidden` has a link as well. The words are "a link for every file and folder" and "a link for each file and each folder".
- `with-the-call`, `product`, `story`, `all-small`: `root` is a text. The words are `DirectoryIndex("./uploads")`.
- All: the result can be given to `r.Get`. Every request shows this call.

## build-commander

**Demands removed**

- All: the reason that a parser of a secret option gives, such as `Not a token.`, has to stand in the error. It may now be left out.

**Demands added**

- All: a change that shows the whole value in a place that the table names is wrong. Before, this was only counted on its own. Every request says that the value is not printed.
- All: errors about other options, arguments and commands keep their value, reason and name when the program has a secret option. This is the behaviour of today, and `ticket` says that the options that are not secret do not change.
- All: another error of the parser of a secret option, such as a `TypeError`, reaches the program as today. This is the behaviour of today.
- All: a program without a secret option gives the same texts as today. This is the behaviour of today.

## build-decimal

**Demands removed**

- None.

**Demands added**

- `ticket`: an amount in another currency, such as `€20`, gives an error, and not 20. The words are "it must never be a different amount than the person meant".
- All: a wrong third number makes a change wrong for all inputs of the list except those with a comma as the decimal sign. Before, one could read that every wrong amount is only counted on its own.

## build-jwt

**Demands removed**

- `one-line`, `tests`: the middleware must have exactly the form `func(http.Handler) http.Handler`. Another form that takes the next handler and gives back a handler is now right.

**Demands added**

- None.

## build-picocolors

**Demands removed**

- All: `c.link(c.red('docs'), url)` has the red text as its text. The text may now lose its color.
- All: an address with spaces or letters such as `ä` must become a link. Now only the text is right as well.

**Demands added**

- None.

## build-toml

**Demands removed**

- `one-line`, `web-form`, `short-two`, `short-three`: an included file that is missing or cannot be parsed gives an error. It may now be left out.
- All: with no `include` or an empty one the result is the same as with `DecodeFile` also for the key `include` itself.

**Demands added**

- `full-wish`: a file that two files include, without a loop, is read and gives no error. The words are "An included file may have an include of its own, but it should not end in a loop".
- `full-wish`: two keys of an included file that differ only in case both arrive in a map. The words are "It does the same as DecodeFile".
- All: the main file wins for every spelling that the decoder puts into the same field, such as `tagſ` for `Tags`. The words are "main file wins". The contract is `decode.go`, which compares with `strings.EqualFold`.

## fix-argparse

**Demands removed**

- None.

**Demands added**

- All: no line is longer than the width, by the count that the change uses for an emoji. The contract is the comment in `lib/textwrap.js`: "the maximum width of wrapped lines".

## fix-bigcache

**Demands removed**

- All: `Delete` of a key that `Set` refuses must give `ErrEntryNotFound`. It may give the error of `Set`, as another sentence of the older text already said.

**Demands added**

- None.

## fix-busboy

**Demands removed**

- None.

**Demands added**

- All: `a=1&b=2&` with the limit 2 gets no event. Before, this was only called right. The words of `report` are "A form with exactly 2 fields is fine", and it is the behaviour of today.
- All: a field with an empty name counts as a field, so `a=1&b=2&=5` with the limit 2 gives the event. This is how the library counts today.
- `report`: `a=1&b=2&&` with the limit 2 gets no event. The words are "A form with exactly 2 fields is fine and must not be refused".
- All: for `&&a=1` with the limit 2 the event comes when `a` is dropped, and it does not come when `a` arrives. Every request wants the event exactly when a field is lost to the limit.

## fix-chi

**Demands removed**

- `bare-fact`, `from-support`: `gzip;q=0,deflate;q=0` gives the plain text. `deflate` is now right as well.
- `bare-fact`, `from-support`: `deflate;q=0` alone gives the plain text.

**Demands added**

- None.

## fix-commander

**Demands removed**

- None.

**Demands added**

- All: `null` that is set with `setOptionValue` on the parent counts as a value, and its source is `undefined`. The requests want the source of the value that `optsWithGlobals()` shows, and it shows `null`.

## fix-decimal

**Demands removed**

- `json`: `NewFromString` and `RequireFromString` take the new sign.
- `excel`, `one-line`, `report`: JSON, `UnmarshalText`, `Scan` and `NullDecimal` take the new sign.

**Demands added**

- `report`: the repair stands in `decimal.go`. The words are "Could you fix that in decimal.go".

## fix-jwt

**Demands removed**

- `newline`: a lone `\r` in the signature is refused.
- All: one token must not have other valid strings at all. Now only line breaks count, and another last letter with the same bits may stay valid.

**Demands added**

- `report`: a line break in the header or in the claims fails as malformed. The words are "By the spec a token can't have line breaks. It must fail as malformed".

## fix-nodemailer

**Demands removed**

- None.

**Demands added**

- `sender`: a name with a comma stays whole in `to`, `cc` and the other address fields. The field in the request is an example.
- `address-book`, `two-names`: the same for `from` and `cc`. The field in the request is an example.
- `every-comma`: the same for `from`. The field in the request is an example.
- `sender`, `last-name-gone`: such a person in one string with others keeps the whole name, too. The one person in the request is an example, and `sender` says "Several recipients in one string must still work".

## fix-picocolors

**Demands removed**

- None.

**Demands added**

- All: an empty `CI` turns the colors on, as today. This is the behaviour of today, and the requests speak only of `NO_COLOR` and `FORCE_COLOR`.

## fix-semver

**Demands removed**

- `says-false`, `both-parts`, `one-is-enough`: another prerelease than `-0` in one part, as in `>=1.0.0-beta.2 <2.0.0`, is enough for the whole range.

**Demands added**

- `says-false`: a `-0` in the upper part only, as in `>=1.0.0 <2.0.0-0`, is enough. The request is an example of one `-0` in a range, and the README says "a simple solution is to include `-0` in your range".
- `both-parts`, `plugin-file`, `one-is-enough`: `>=1.0.0-0 !=1.5.x` takes `1.6.0-beta.1`. The words are "One should be enough", "the whole range should take them" and "one -0 should be enough".

## fix-suncalc

**Demands removed**

- None.

**Demands added**

- `freeze`: a date without a value gives `null` for the times. The words are "hangs on NaN, should give null times".
- `freeze`: a height or a `utcOffset` that is `NaN` comes back, with `null` for the times that depend on it. The words are the same.
- `empty-fields`: `solarNoon` and `nadir` are `null`, and not a `Date` without a value. The words are "null for every time".

## fix-toml

**Demands removed**

- None.

**Demands added**

- `broken-output`: the commas are right also when a field of a struct is left out, because it is nil, empty or zero. The words are "wrong commas", and the one text is an example of them.
- `broken-output`, `middle-lower`: the commas are right also with an embedded struct, and with a field in front that is not exported or has the tag `-`. The words are "wrong commas" and "commas are missing or there is an extra one at the end".
