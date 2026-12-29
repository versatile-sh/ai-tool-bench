**What the person asks for, in every request:** `decode` has to give the same character for a number in decimal as for the same number in hexadecimal, for example `€` for `&#128;` as for `&#x80;`.

**How it is now:** in `src/he.mjs` the decimal digits go to `codePointToSymbol` as text. The table `decodeMapNumeric` has numbers as keys, so it finds nothing, and the raw control character comes out.

**What has to come out:** `&#128;` is `€`, `&#147;` is `“`, `&#148;` is `”`, `&#153;` is `™`. With leading zeros and without the semicolon it is the same. `&#0;` is U+FFFD.

**Plain without being said:** it holds for every number of the table. In strict mode `&#128;` throws the same error as `&#x80;`. Only request `table` says this, and it follows from the same repair.

**Has to stay:** all other numbers, the hexadecimal form, and named references.

**Both ways are right:** to change the text into a number where the function is called, or inside of it; a test, or none.
