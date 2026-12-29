# One change in many places with comby, a second test

[The first test](../rewrite/README.md) had 13 projects, and it ended without a proof. A typical job cost [14.5%](../../results/agent-rewrite-comby.json "comparisons[arm=comby,against=no-tool].metrics.cost in dollars.geomean_change_pct") more with comby, and ten of twelve projects that differed went that way. That is one too few for our rule. More sessions of the same projects would not answer it. This page has a new test with 24 other projects.

**Published so far:**

<!-- table: published -->
- [The same change in many places, with and without comby, in 24 new projects](../../results/agent-comby-again.md)
<!-- /table -->

This page was written on 29 December 2026, before the first session.

## The question

**Does a whole job cost more or less at list price when comby 1.9.0 is installed?** Beside it stands how many jobs come out right. Nothing else is a question. The other numbers are shown without a verdict.

| Side | What is added |
|---|---|
| `no-tool` | nothing |
| `comby` | the program, and one sentence: its name, its version, what it does and where its help is |

The note does not ask the agent to use the program. Program, note and settings are those of [the first test](../rewrite-comby.toml). The third side of the first test, a note about another program, is not here: with it a job cost about as much as with nothing added.

## The jobs

One job for each project, twelve in Go and twelve in JavaScript or TypeScript. Together they have 2,123 places. None of the projects is in the first test.

| Job | Project | What changes | Places | What must stay |
|---|---|---|---:|---|
| `go-replace-cmp` | [go-cmp](https://github.com/google/go-cmp/tree/d48f6b5daa4acf1fa41cd641c703d4986c5870f8) | `strings.Replace` with -1 to `strings.ReplaceAll` | 6 | nothing |
| `go-replace-hjson` | [hjson-go](https://github.com/hjson/hjson-go/tree/ecc6c06ddcb83b5b1b2e4aace9dace5f9f2a4b49) | `bytes.Replace` and `strings.Replace` with -1 to `ReplaceAll` | 12 | nothing |
| `go-expected-second` | [barcode](https://github.com/boombuler/barcode/tree/ac47087d4ebfd03cac88615eb4d8da74250648c9) | another order for the arguments of `compareIntSlice` | 13 | the other helpers of the tests |
| `js-includes-validator` | [validator.js](https://github.com/validatorjs/validator.js/tree/9ff342479591ca5a43cb30000195bcf55c1bbed9) | checks with `indexOf` to `includes` | 14, and 2 that may change | indexOf where the position is needed, and checks for a beginning |
| `go-t-first-copier` | [copier](https://github.com/jinzhu/copier/tree/c6b47b092d9840406d0abc347e68a28a7b812643) | another order for the arguments of `checkEmployee` | 19 | checkEmployee2, a helper with a similar name |
| `js-node-second` | [postcss](https://github.com/postcss/postcss/tree/b6c8ec308e3122ef6c90f905ddd929faf6233e87) | another order for the arguments of `checkOffset` | 22 | nothing |
| `js-message-first` | [ws](https://github.com/websockets/ws/tree/5fe9ed08b41905c38f1e91cad61e26db927bf3df) | another order for the arguments of `createError` | 23 | nothing |
| `go-size-first` | [btree](https://github.com/tidwall/btree/tree/58eb5f5d674059a18310b0a5b62b754efb23e572) | another order for the arguments of `randString` | 26 | nothing |
| `go-result-first` | [schema](https://github.com/gorilla/schema/tree/cd59f2f12cbdfa9c06aa63e425d1fe4a806967ff) | another order for the arguments of `valExists` | 26 | valsExist and valNotExists, two helpers with similar names |
| `js-name-first` | [pako](https://github.com/nodeca/pako/tree/23c04ddd2202a3dca75f27cac1855bddc92797d7) | another order for the arguments of `createSample` | 41 | nothing |
| `js-value-first` | [node-semver](https://github.com/npm/node-semver/tree/10745038c12c6f98e0079b3f28365f28bf74f8e2) | another order for the arguments of `createToken` | 44 | nothing |
| `go-line-first` | [gopher-lua](https://github.com/yuin/gopher-lua/tree/75f497656b1c6864139dd2a7d88cf96d09550814) | another order for the arguments of `AddABC` | 50 | AddABx and AddASbx, two methods with similar names |
| `go-t-first-stats` | [stats](https://github.com/montanaflynn/stats/tree/58db28338f4801010a1ad1c0d08fb1d69e0ff17c) | another order for the arguments of `test` | 53 | nothing |
| `js-container-first` | [Leaflet](https://github.com/Leaflet/Leaflet/tree/3136c6ed6ddd72a87cd68e754cb5fb8651ebe973) | another order for the arguments of `removeMapContainer` | 66 | nothing |
| `js-own-showdown` | [showdown](https://github.com/showdownjs/showdown/tree/d1a8d16344b855ea2f37677ee8a9e0cc2c597ea4) | `hasOwnProperty.call` to `Object.hasOwn` | 67, and 5 that may change | hasOwnProperty in another form |
| `js-strict-express` | [express](https://github.com/expressjs/express/tree/2b40687138943154feb41dbf378b3c795db54c72) | `assert.equal` to `assert.strictEqual` | 82 | other asserts |
| `go-want-first` | [etree](https://github.com/beevik/etree/tree/e8948b0efce89d3b3ba33f0c4457b8f5de9dcffa) | another order for the arguments of `checkStrEq` | 91 | checkIntEq, checkBoolEq and other helpers with similar names |
| `go-any-csv` | [gocsv](https://github.com/gocarina/gocsv/tree/f376f13244814d6d8764ea2b6cc7bc5a99855252) | `interface{}` to `any` | 93 | interfaces that have methods |
| `js-patch-first` | [jsdiff](https://github.com/kpdecker/jsdiff/tree/96bd4f241cb43408913d5000b2d591c499fccad9) | another order for the arguments of `applyPatch` | 116 | applyPatches, a function with a similar name |
| `js-marker-last` | [esprima](https://github.com/jquery/esprima/tree/512cd66c6ffd6083144b0150f09670e426252776) | another order for the arguments of `finalize` | 143 | nothing |
| `go-keys-early` | [gods](https://github.com/emirpasic/gods/tree/1d83d5ae39fbb0de45a60365791ff1c8b9bae953) | another order for the arguments of `assertValidTreeNode` | 176 | assertValidTree, a helper with a similar name |
| `js-actual-first` | [argparse](https://github.com/nodeca/argparse/tree/36a3ad86c88009681e0f3c59990ac18f54604478) | another order for the arguments of `assertEqual` | 247 | other helpers with similar names |
| `go-path-first` | [xpath](https://github.com/antchfx/xpath/tree/b434a4cb832425b1c21c7ab7e871b54fd79c9666) | another order for the arguments of `test_xpath_elements` | 310 | test_xpath_eval, test_xpath_count and other helpers with similar names |
| `js-offset-first` | [ssh2](https://github.com/mscdex/ssh2/tree/0bd819100bae2c0fb12f447f1043b3bf9372f16a) | another order for the arguments of `writeUInt32BE` | 383 | the method of a buffer that has the same name |

Each job has three wordings, and each run has another one. We chose the projects by three rules: a free licence, one change that one rule can describe, and a finished code that can be built without the internet. Nobody tried a job with a model or with comby before this page was written.

## What is right

A program decides alone, and nobody reads. That is new. In the first test readers decided about changes that the program did not know.

1. **Every place is changed.** [`right`](../rewrite/right) finds the places with the parser of the language, and [`places.toml`](places.toml) says how for each job. A place is right when it has a text of the list. A place with any other text is not right, even if it works. Spaces, line breaks and comments are not judged.
2. **The code still builds,** and its tests pass. In Go all tests of the project run, except in gopher-lua, where one small program needs a package that is not there. In three projects the untouched code already fails one or two of the checks of `go vet`, and these are off there. In JavaScript the packages are missing. So only argparse runs its own tests. For ws and node-semver a small program of ours compares the errors and the expressions with those before the work. For the other nine only names, syntax and, in TypeScript, types are checked.
3. **A change beside the places is counted, and it is not wrong,** as long as the code builds and its tests pass. The page of the result shows the number for each side. One thing is refused: a file with more than 30 lines that were only printed again in another layout.

## What counts as proven

- **Dearer or cheaper** is proven when the whole 95% range of the typical change is on one side of zero, and [the coin test](../../docs/EXACT-RULES.md#the-sign-test-over-the-families) is below 0.025. When all 24 projects differ, this takes 18 of them.
- **Everything else is "not proven".** Then the page says which saving and which extra cost the range excludes.
- **Independent pieces of evidence:** 24 projects, each with the average of its three runs.
- **One size, one look at the end.** The test is not made larger afterwards, whatever comes out. The 13 projects of the first test are not added to it.
- A session in which the agent did not use comby stays in the comparison. The page says how many there were.

If the numbers of the first test hold, a test of this size proves the extra cost in about 80 of 100 recordings. If the true difference is half as large, nobody knows.

## What it costs

| Size | Sessions | Expected, list price | Stops at |
|---|---:|---:|---:|
| `pilot` | 4 | $0.7 | $15 |
| `final` | 144 | $24 | $45 |

The pilot shows only whether everything runs. It has a folder of its own, counts nowhere, and is compared with nothing.

## What it cannot show

- All 24 are changes that one rule can describe, and in 18 of them the arguments of one function get another order. That is the work comby is made for. Changes that need a new thought at each place are something else.
- The projects are public, so the model may know them.
- Another model, another effort, or an agent that a skill has taught to use comby.

## Checked without a model

[`TestTheCheckOfTheSecondTestOfCombyNeedsNoReader`](../../internal/session/comby_again_test.go) runs the whole check of every job in containers. The untouched code fails, and only because of its places. The right result passes, also with a new file beside it. One missed place fails, and so does one place with another text. [`TestEveryListIsWhatTheParserOfTheLanguageFinds`](../../cmd/rewrites/main_test.go) compares every list with the parser. A script also played the model, once on each side: comby is there on its side only.

## What was fixed

| Part | SHA-256 |
|---|---|
| [`sessions/comby-again.toml`](../comby-again.toml) | `9feabd7de6d5c1f2e7c783d34bef907d81682bfbf18c7ae8daa3228b2d2b2ed4` |
| [`sessions/comby-again-case.toml`](../comby-again-case.toml) | `ac2aec7cd77f99dbae263d8d8a43395381f92bc43b1017c94e670e3f1725afd5` |
| [`sessions/rewrite/lib`](../rewrite/lib) | `42f3514188544ffabf4f1193a48380a1be1f62293c36ed2f6260ff47d92d7b68` |
| [`sessions/comby-again/tasks`](tasks) | `ac02dd4f3a7423303706a91fcb74140a445ec8c9c57be66ab8b20279d19070ad` |

A test compares them. For a folder it takes the name and the text of every file.

On 29 December 2026 the mark "main" at the only comparison was taken out of the case file, because our program refuses it. [Nothing is reckoned in another way](../../docs/CHANGES.md#case-files-that-our-program-refused). On the same day, after the recording, the line `independent_items` was taken out for the same reason.

[What came out](../comby-again-result/README.md), and which mistakes of ours we found in it.

## Commands

```sh
go test -run SecondTestOfComby ./internal/session              # free: the check of every job, in containers
go run ./cmd/sessions sizes --plan sessions/comby-again.toml   # free: sessions and price
```
