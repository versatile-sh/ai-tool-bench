# esbuild 0.28.2 minifying code before an agent reads it

**The idea.** Minify a source file before an agent reads it, and compare with removing indentation by hand.

**Question.** How many tokens does minifying a source file save, and what does a reader lose?

## How this test is built

|  |  |
|---|---|
| **Test** | Code reading |
| **Jobs** | JavaScript files of Express |
| **Runs** | 3 per item and side; one different byte stops the case |
| **Agent** | none: the tool runs directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Those facts still visible. Whether the agent could still edit the original file is not measured. |
| **Who judges** | a program: it looks for function names, member calls, the first words of comments and of text literals |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Every .js file under lib/, examples/ and test/ of Express 5.2.1 between 1,500 and 30,000 characters that has at least one fact to check. Each example folder, lib and test are one family each, and all come from one project. esbuild is a bundler made to ship code, not to feed a model. Checked: function names and the first words of comments and of member calls on exports, app, res and req, plus the first words of text literals, searched as exact text. Comments in other shapes, line numbers and the layout are not checked. Minified code cannot be used to edit the original file, which this case does not measure. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 2,333 of 2,333 (100.0%) | 114,402 | the reference | 113,887 | the reference | 456,851 | the reference |
| strip-indent | information still visible: 2,333 of 2,333 (100.0%) | 99,703 | -7.8% (-11.2% to -6.0%) | 99,322 | -7.4% (-11.2% to -5.7%) | 375,767 | -8.6% (-15.7% to -5.5%) |
| minify-whitespace | information still visible: 1,785 of 2,333 (76.5%) | 82,602 | -46.5% (-54.5% to -35.0%) | 81,606 | -47.1% (-55.2% to -35.6%) | 310,708 | -48.8% (-56.8% to -38.8%) |
| minify | information still visible: 1,758 of 2,333 (75.4%) | 80,450 | -49.5% (-57.1% to -37.7%) | 79,491 | -50.0% (-57.8% to -38.2%) | 278,146 | -55.7% (-62.3% to -45.7%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, raw. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

## How to read the numbers

- **Quality** is how often the job was still done right, or how much of the original information is still there. A saving is good only when quality held.
- **Held** means that a loss of quality of 10 points or more is excluded, or that nothing is missing where everything was counted. **Not proven** means that the runs are too few to exclude that loss, even when none of them failed.
- **In most examples** is all that a verdict claims: the tool was better, or worse, more often than luck explains. When some examples stayed the same, the verdict speaks only about the others and says how many did not change. It is no promise for the average or for a bill, because a few examples can change much more than all others. For that, read the typical change with its interval, the total and the worst item.
- **Typical change** is the geometric mean of the changes, in which every item weighs the same and halving and doubling cancel out: -20% means that a typical item became one fifth smaller.
- **95% interval** is the range that the data leave open for the typical change. If the whole test were repeated many times with other examples of the same kind, about 95 of 100 such ranges should hold the true change. Where a few examples change far more than the others, it is fewer. A wide range means an unsure answer.
- **Too few to tell** means fewer than 6 independent items: even if all of them got better, luck alone does that too often. Items that resemble each other, such as three searches in the same project, count as one.
- **Solid** means that the answer about the saving stayed the same when any single item was removed, when the random draws changed, when a second test was used, when a second token counter was used and when all questions of the test were asked at once, and that the items with a quality check give the same answer as the others. A solid "not proven" only means that these data never give a clear answer.
- **Fragile** means that at least one of these attempts changed the answer, so do not rely on it alone.

## Verdicts and their proof

### minify vs raw

**Thesis.** Full minifying makes code much smaller and keeps the function names and comments a reader relies on.

**Verdict: shorter text in most examples, but information is missing.**

**Quality first**

- information still visible: 1,758 of 2,333 (75.4%), against 2,333 of 2,333 (100.0%); difference -24.6 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -49.5%; 95% interval: -57.1% to -37.7%
- better in 9 items, worse in 0, equal in 0; a fair coin would split 9 items at least this unevenly with probability 0.0039
- same exit code as the original in 63 of 63
- tokens_cl100k: -50.0% (-57.8% to -38.2%), shorter text
- bytes: -55.7% (-62.3% to -45.7%), shorter text

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 9 of 9 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0039 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0117

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -37.7%).

**What this test could have seen on tokens:** a real change of -36.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### minify-whitespace vs raw

**Thesis.** Removing only whitespace with esbuild makes code smaller and keeps names and comments.

**Verdict: shorter text in most examples, but information is missing.**

**Quality first**

- information still visible: 1,785 of 2,333 (76.5%), against 2,333 of 2,333 (100.0%); difference -23.5 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -46.5%; 95% interval: -54.5% to -35.0%
- better in 9 items, worse in 0, equal in 0; a fair coin would split 9 items at least this unevenly with probability 0.0039
- same exit code as the original in 63 of 63
- tokens_cl100k: -47.1% (-55.2% to -35.6%), shorter text
- bytes: -48.8% (-56.8% to -38.8%), shorter text

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 9 of 9 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0039 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0117

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -35.0%).

**What this test could have seen on tokens:** a real change of -35.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### minify vs strip-indent

**Thesis.** Minifying is smaller than removing indentation and blank lines with two standard commands.

**Verdict: shorter text in most examples, but information is missing.**

**Quality first**

- information still visible: 1,758 of 2,333 (75.4%), against 2,333 of 2,333 (100.0%); difference -24.6 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -45.2%; 95% interval: -54.1% to -29.9%
- better in 9 items, worse in 0, equal in 0; a fair coin would split 9 items at least this unevenly with probability 0.0039
- same exit code as the original in 63 of 63
- tokens_cl100k: -46.0% (-55.0% to -30.5%), shorter text
- bytes: -51.5% (-59.7% to -37.2%), shorter text

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 9 of 9 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0039 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0117

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -29.9%).

**What this test could have seen on tokens:** a real change of -40.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| minify vs raw | information still visible | 2,333 of 2,333 (100.0%) | 1,758 of 2,333 (75.4%) | -24.6 points, everything counted | 0 / 575 / 1,758 | everything counted | **worse** |
| minify-whitespace vs raw | information still visible | 2,333 of 2,333 (100.0%) | 1,785 of 2,333 (76.5%) | -23.5 points, everything counted | 0 / 548 / 1,785 | everything counted | **worse** |
| minify vs strip-indent | information still visible | 2,333 of 2,333 (100.0%) | 1,758 of 2,333 (75.4%) | -24.6 points, everything counted | 0 / 575 / 1,758 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| minify vs raw | tokens | 114,402 | 80,450 | -29.7% | -49.8% | -49.5% | -57.1% to -37.7% | 9 / 0 / 0 | 0.0039 | 0 | shorter text |
| minify vs raw | tokens_cl100k | 113,887 | 79,491 | -30.2% | -50.0% | -50.0% | -57.8% to -38.2% | 9 / 0 / 0 | 0.0039 | 0 | shorter text |
| minify vs raw | bytes | 456,851 | 278,146 | -39.1% | -55.0% | -55.7% | -62.3% to -45.7% | 9 / 0 / 0 | 0.0039 | 0 | shorter text |
| minify-whitespace vs raw | tokens | 114,402 | 82,602 | -27.8% | -47.3% | -46.5% | -54.5% to -35.0% | 9 / 0 / 0 | 0.0039 | 0 | shorter text |
| minify-whitespace vs raw | tokens_cl100k | 113,887 | 81,606 | -28.3% | -47.7% | -47.1% | -55.2% to -35.6% | 9 / 0 / 0 | 0.0039 | 0 | shorter text |
| minify-whitespace vs raw | bytes | 456,851 | 310,708 | -32.0% | -48.9% | -48.8% | -56.8% to -38.8% | 9 / 0 / 0 | 0.0039 | 0 | shorter text |
| minify vs strip-indent | tokens | 99,703 | 80,450 | -19.3% | -46.6% | -45.2% | -54.1% to -29.9% | 9 / 0 / 0 | 0.0039 | 0 | shorter text |
| minify vs strip-indent | tokens_cl100k | 99,322 | 79,491 | -20.0% | -47.0% | -46.0% | -55.0% to -30.5% | 9 / 0 / 0 | 0.0039 | 0 | shorter text |
| minify vs strip-indent | bytes | 375,767 | 278,146 | -26.0% | -52.6% | -51.5% | -59.7% to -37.2% | 9 / 0 / 0 | 0.0039 | 0 | shorter text |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | strip-indent | minify-whitespace | minify | raw: facts | strip-indent: facts | minify-whitespace: facts | minify: facts |
|---|---|---|---|---|---|---|---|---|
| `examples-auth-index-js` | [898](evidence/esbuild-minify/examples-auth-index-js.raw.txt) | [824](evidence/esbuild-minify/examples-auth-index-js.strip-indent.txt) | [569](evidence/esbuild-minify/examples-auth-index-js.minify-whitespace.txt) | [532](evidence/esbuild-minify/examples-auth-index-js.minify.txt) | 46 of 46 | 46 of 46 | 21 of 46 | 21 of 46 |
| `examples-error-pages-index-js` | [663](evidence/esbuild-minify/examples-error-pages-index-js.raw.txt) | [630](evidence/esbuild-minify/examples-error-pages-index-js.strip-indent.txt) | [268](evidence/esbuild-minify/examples-error-pages-index-js.minify-whitespace.txt) | [259](evidence/esbuild-minify/examples-error-pages-index-js.minify.txt) | 49 of 49 | 49 of 49 | 16 of 49 | 16 of 49 |
| `examples-mvc-index-js` | [550](evidence/esbuild-minify/examples-mvc-index-js.raw.txt) | [513](evidence/esbuild-minify/examples-mvc-index-js.strip-indent.txt) | [280](evidence/esbuild-minify/examples-mvc-index-js.minify-whitespace.txt) | [270](evidence/esbuild-minify/examples-mvc-index-js.minify.txt) | 41 of 41 | 41 of 41 | 17 of 41 | 17 of 41 |
| `examples-mvc-lib-boot-js` | [563](evidence/esbuild-minify/examples-mvc-lib-boot-js.raw.txt) | [491](evidence/esbuild-minify/examples-mvc-lib-boot-js.strip-indent.txt) | [388](evidence/esbuild-minify/examples-mvc-lib-boot-js.minify-whitespace.txt) | [360](evidence/esbuild-minify/examples-mvc-lib-boot-js.minify.txt) | 18 of 18 | 18 of 18 | 9 of 18 | 9 of 18 |
| `examples-resource-index-js` | [678](evidence/esbuild-minify/examples-resource-index-js.raw.txt) | [623](evidence/esbuild-minify/examples-resource-index-js.strip-indent.txt) | [434](evidence/esbuild-minify/examples-resource-index-js.minify-whitespace.txt) | [412](evidence/esbuild-minify/examples-resource-index-js.minify.txt) | 14 of 14 | 14 of 14 | 9 of 14 | 9 of 14 |
| `examples-route-middleware-index-js` | 636 | 597 | 335 | 319 | 32 of 32 | 32 of 32 | 18 of 32 | 18 of 32 |
| `examples-view-locals-index-js` | [778](evidence/esbuild-minify/examples-view-locals-index-js.raw.txt) | [719](evidence/esbuild-minify/examples-view-locals-index-js.strip-indent.txt) | [335](evidence/esbuild-minify/examples-view-locals-index-js.minify-whitespace.txt) | [305](evidence/esbuild-minify/examples-view-locals-index-js.minify.txt) | 42 of 42 | 42 of 42 | 11 of 42 | 11 of 42 |
| `examples-web-service-index-js` | [801](evidence/esbuild-minify/examples-web-service-index-js.raw.txt) | [767](evidence/esbuild-minify/examples-web-service-index-js.strip-indent.txt) | [351](evidence/esbuild-minify/examples-web-service-index-js.minify-whitespace.txt) | [335](evidence/esbuild-minify/examples-web-service-index-js.minify.txt) | 46 of 46 | 46 of 46 | 11 of 46 | 11 of 46 |
| `lib-application-js` | [3,559](evidence/esbuild-minify/lib-application-js.raw.txt) | [3,290](evidence/esbuild-minify/lib-application-js.strip-indent.txt) | [1,564](evidence/esbuild-minify/lib-application-js.minify-whitespace.txt) | [1,419](evidence/esbuild-minify/lib-application-js.minify.txt) | 135 of 135 | 135 of 135 | 46 of 135 | 43 of 135 |
| `lib-express-js` | [387](evidence/esbuild-minify/lib-express-js.raw.txt) | [373](evidence/esbuild-minify/lib-express-js.strip-indent.txt) | [267](evidence/esbuild-minify/lib-express-js.minify-whitespace.txt) | [260](evidence/esbuild-minify/lib-express-js.minify.txt) | 21 of 21 | 21 of 21 | 13 of 21 | 13 of 21 |
| `lib-request-js` | [3,111](evidence/esbuild-minify/lib-request-js.raw.txt) | [3,005](evidence/esbuild-minify/lib-request-js.strip-indent.txt) | [995](evidence/esbuild-minify/lib-request-js.minify-whitespace.txt) | [890](evidence/esbuild-minify/lib-request-js.minify.txt) | 101 of 101 | 101 of 101 | 27 of 101 | 27 of 101 |
| `lib-response-js` | [6,525](evidence/esbuild-minify/lib-response-js.raw.txt) | [5,994](evidence/esbuild-minify/lib-response-js.strip-indent.txt) | [2,755](evidence/esbuild-minify/lib-response-js.minify-whitespace.txt) | [2,416](evidence/esbuild-minify/lib-response-js.minify.txt) | 198 of 198 | 198 of 198 | 70 of 198 | 63 of 198 |
| `lib-utils-js` | [1,393](evidence/esbuild-minify/lib-utils-js.raw.txt) | [1,291](evidence/esbuild-minify/lib-utils-js.strip-indent.txt) | [685](evidence/esbuild-minify/lib-utils-js.minify-whitespace.txt) | [637](evidence/esbuild-minify/lib-utils-js.minify.txt) | 46 of 46 | 46 of 46 | 26 of 46 | 25 of 46 |
| `lib-view-js` | [1,008](evidence/esbuild-minify/lib-view-js.raw.txt) | [916](evidence/esbuild-minify/lib-view-js.strip-indent.txt) | [568](evidence/esbuild-minify/lib-view-js.minify-whitespace.txt) | [499](evidence/esbuild-minify/lib-view-js.minify.txt) | 32 of 32 | 32 of 32 | 14 of 32 | 12 of 32 |
| `test-Route-js` | [1,545](evidence/esbuild-minify/test-Route-js.raw.txt) | [1,327](evidence/esbuild-minify/test-Route-js.strip-indent.txt) | [1,187](evidence/esbuild-minify/test-Route-js.minify-whitespace.txt) | [1,112](evidence/esbuild-minify/test-Route-js.minify.txt) | 23 of 23 | 23 of 23 | 22 of 23 | 21 of 23 |
| `test-Router-js` | [4,322](evidence/esbuild-minify/test-Router-js.raw.txt) | [3,822](evidence/esbuild-minify/test-Router-js.strip-indent.txt) | [3,265](evidence/esbuild-minify/test-Router-js.minify-whitespace.txt) | [3,141](evidence/esbuild-minify/test-Router-js.minify.txt) | 48 of 48 | 48 of 48 | 48 of 48 | 47 of 48 |
| `test-acceptance-auth-js` | [762](evidence/esbuild-minify/test-acceptance-auth-js.raw.txt) | [612](evidence/esbuild-minify/test-acceptance-auth-js.strip-indent.txt) | [588](evidence/esbuild-minify/test-acceptance-auth-js.minify-whitespace.txt) | [580](evidence/esbuild-minify/test-acceptance-auth-js.minify.txt) | 15 of 15 | 15 of 15 | 15 of 15 | 15 of 15 |
| `test-acceptance-cookies-js` | [441](evidence/esbuild-minify/test-acceptance-cookies-js.raw.txt) | [351](evidence/esbuild-minify/test-acceptance-cookies-js.strip-indent.txt) | [344](evidence/esbuild-minify/test-acceptance-cookies-js.minify-whitespace.txt) | [339](evidence/esbuild-minify/test-acceptance-cookies-js.minify.txt) | 11 of 11 | 11 of 11 | 11 of 11 | 11 of 11 |
| `test-app-engine-js` | [558](evidence/esbuild-minify/test-app-engine-js.raw.txt) | [498](evidence/esbuild-minify/test-app-engine-js.strip-indent.txt) | [466](evidence/esbuild-minify/test-app-engine-js.minify-whitespace.txt) | [456](evidence/esbuild-minify/test-app-engine-js.minify.txt) | 11 of 11 | 11 of 11 | 11 of 11 | 11 of 11 |
| `test-app-js` | [641](evidence/esbuild-minify/test-app-js.raw.txt) | [559](evidence/esbuild-minify/test-app-js.strip-indent.txt) | [536](evidence/esbuild-minify/test-app-js.minify-whitespace.txt) | [521](evidence/esbuild-minify/test-app-js.minify.txt) | 21 of 21 | 21 of 21 | 21 of 21 | 21 of 21 |
| `test-app-listen-js` | [425](evidence/esbuild-minify/test-app-listen-js.raw.txt) | [377](evidence/esbuild-minify/test-app-listen-js.strip-indent.txt) | [316](evidence/esbuild-minify/test-app-listen-js.minify-whitespace.txt) | [286](evidence/esbuild-minify/test-app-listen-js.minify.txt) | 13 of 13 | 13 of 13 | 10 of 13 | 10 of 13 |
| `test-app-options-js` | [729](evidence/esbuild-minify/test-app-options-js.raw.txt) | [623](evidence/esbuild-minify/test-app-options-js.strip-indent.txt) | [595](evidence/esbuild-minify/test-app-options-js.minify-whitespace.txt) | [590](evidence/esbuild-minify/test-app-options-js.minify.txt) | 15 of 15 | 15 of 15 | 15 of 15 | 15 of 15 |
| `test-app-param-js` | [1,907](evidence/esbuild-minify/test-app-param-js.raw.txt) | [1,621](evidence/esbuild-minify/test-app-param-js.strip-indent.txt) | [1,446](evidence/esbuild-minify/test-app-param-js.minify-whitespace.txt) | [1,401](evidence/esbuild-minify/test-app-param-js.minify.txt) | 19 of 19 | 19 of 19 | 19 of 19 | 19 of 19 |
| `test-app-render-js` | [2,414](evidence/esbuild-minify/test-app-render-js.raw.txt) | [2,123](evidence/esbuild-minify/test-app-render-js.strip-indent.txt) | [1,937](evidence/esbuild-minify/test-app-render-js.minify-whitespace.txt) | [1,899](evidence/esbuild-minify/test-app-render-js.minify.txt) | 37 of 37 | 37 of 37 | 37 of 37 | 37 of 37 |
| `test-app-request-js` | [782](evidence/esbuild-minify/test-app-request-js.raw.txt) | [660](evidence/esbuild-minify/test-app-request-js.strip-indent.txt) | [606](evidence/esbuild-minify/test-app-request-js.minify-whitespace.txt) | [551](evidence/esbuild-minify/test-app-request-js.minify.txt) | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `test-app-response-js` | [790](evidence/esbuild-minify/test-app-response-js.raw.txt) | [668](evidence/esbuild-minify/test-app-response-js.strip-indent.txt) | [608](evidence/esbuild-minify/test-app-response-js.minify-whitespace.txt) | [559](evidence/esbuild-minify/test-app-response-js.minify.txt) | 8 of 8 | 8 of 8 | 8 of 8 | 8 of 8 |
| `test-app-route-js` | [1,137](evidence/esbuild-minify/test-app-route-js.raw.txt) | [961](evidence/esbuild-minify/test-app-route-js.strip-indent.txt) | [860](evidence/esbuild-minify/test-app-route-js.minify-whitespace.txt) | [809](evidence/esbuild-minify/test-app-route-js.minify.txt) | 20 of 20 | 20 of 20 | 20 of 20 | 17 of 20 |
| `test-app-router-js` | [7,511](evidence/esbuild-minify/test-app-router-js.raw.txt) | [6,426](evidence/esbuild-minify/test-app-router-js.strip-indent.txt) | [5,693](evidence/esbuild-minify/test-app-router-js.minify-whitespace.txt) | [5,575](evidence/esbuild-minify/test-app-router-js.minify.txt) | 111 of 111 | 111 of 111 | 109 of 111 | 104 of 111 |
| `test-app-routes-error-js` | [360](evidence/esbuild-minify/test-app-routes-error-js.raw.txt) | [308](evidence/esbuild-minify/test-app-routes-error-js.strip-indent.txt) | [274](evidence/esbuild-minify/test-app-routes-error-js.minify-whitespace.txt) | [267](evidence/esbuild-minify/test-app-routes-error-js.minify.txt) | 6 of 6 | 6 of 6 | 6 of 6 | 6 of 6 |
| `test-app-use-js` | [3,534](evidence/esbuild-minify/test-app-use-js.raw.txt) | [3,018](evidence/esbuild-minify/test-app-use-js.strip-indent.txt) | [2,715](evidence/esbuild-minify/test-app-use-js.minify-whitespace.txt) | [2,610](evidence/esbuild-minify/test-app-use-js.minify.txt) | 33 of 33 | 33 of 33 | 33 of 33 | 33 of 33 |
| `test-config-js` | [1,319](evidence/esbuild-minify/test-config-js.raw.txt) | [1,156](evidence/esbuild-minify/test-config-js.strip-indent.txt) | [1,133](evidence/esbuild-minify/test-config-js.minify-whitespace.txt) | [1,127](evidence/esbuild-minify/test-config-js.minify.txt) | 35 of 35 | 35 of 35 | 35 of 35 | 35 of 35 |
| `test-express-json-js` | [6,162](evidence/esbuild-minify/test-express-json-js.raw.txt) | [5,377](evidence/esbuild-minify/test-express-json-js.strip-indent.txt) | [4,939](evidence/esbuild-minify/test-express-json-js.minify-whitespace.txt) | [4,901](evidence/esbuild-minify/test-express-json-js.minify.txt) | 97 of 97 | 97 of 97 | 93 of 97 | 93 of 97 |
| `test-express-raw-js` | [4,166](evidence/esbuild-minify/test-express-raw-js.raw.txt) | [3,701](evidence/esbuild-minify/test-express-raw-js.strip-indent.txt) | [3,321](evidence/esbuild-minify/test-express-raw-js.minify-whitespace.txt) | [3,270](evidence/esbuild-minify/test-express-raw-js.minify.txt) | 67 of 67 | 67 of 67 | 66 of 67 | 66 of 67 |
| `test-express-static-js` | [5,844](evidence/esbuild-minify/test-express-static-js.raw.txt) | [4,931](evidence/esbuild-minify/test-express-static-js.strip-indent.txt) | [4,517](evidence/esbuild-minify/test-express-static-js.minify-whitespace.txt) | [4,465](evidence/esbuild-minify/test-express-static-js.minify.txt) | 121 of 121 | 121 of 121 | 121 of 121 | 121 of 121 |
| `test-express-text-js` | [4,530](evidence/esbuild-minify/test-express-text-js.raw.txt) | [3,970](evidence/esbuild-minify/test-express-text-js.strip-indent.txt) | [3,667](evidence/esbuild-minify/test-express-text-js.minify-whitespace.txt) | [3,634](evidence/esbuild-minify/test-express-text-js.minify.txt) | 77 of 77 | 77 of 77 | 76 of 77 | 76 of 77 |
| `test-express-urlencoded-js` | [6,610](evidence/esbuild-minify/test-express-urlencoded-js.raw.txt) | [5,730](evidence/esbuild-minify/test-express-urlencoded-js.strip-indent.txt) | [5,320](evidence/esbuild-minify/test-express-urlencoded-js.minify-whitespace.txt) | [5,308](evidence/esbuild-minify/test-express-urlencoded-js.minify.txt) | 95 of 95 | 95 of 95 | 94 of 95 | 94 of 95 |
| `test-req-accepts-js` | [720](evidence/esbuild-minify/test-req-accepts-js.raw.txt) | [602](evidence/esbuild-minify/test-req-accepts-js.strip-indent.txt) | [565](evidence/esbuild-minify/test-req-accepts-js.minify-whitespace.txt) | [565](evidence/esbuild-minify/test-req-accepts-js.minify.txt) | 14 of 14 | 14 of 14 | 14 of 14 | 14 of 14 |
| `test-req-baseUrl-js` | [572](evidence/esbuild-minify/test-req-baseUrl-js.raw.txt) | [494](evidence/esbuild-minify/test-req-baseUrl-js.strip-indent.txt) | [472](evidence/esbuild-minify/test-req-baseUrl-js.minify-whitespace.txt) | [441](evidence/esbuild-minify/test-req-baseUrl-js.minify.txt) | 7 of 7 | 7 of 7 | 7 of 7 | 7 of 7 |
| `test-req-fresh-js` | [429](evidence/esbuild-minify/test-req-fresh-js.raw.txt) | [365](evidence/esbuild-minify/test-req-fresh-js.strip-indent.txt) | [352](evidence/esbuild-minify/test-req-fresh-js.minify-whitespace.txt) | [345](evidence/esbuild-minify/test-req-fresh-js.minify.txt) | 8 of 8 | 8 of 8 | 8 of 8 | 8 of 8 |
| `test-req-host-js` | [838](evidence/esbuild-minify/test-req-host-js.raw.txt) | [688](evidence/esbuild-minify/test-req-host-js.strip-indent.txt) | [665](evidence/esbuild-minify/test-req-host-js.minify-whitespace.txt) | [664](evidence/esbuild-minify/test-req-host-js.minify.txt) | 17 of 17 | 17 of 17 | 17 of 17 | 17 of 17 |
| `test-req-hostname-js` | [1,030](evidence/esbuild-minify/test-req-hostname-js.raw.txt) | [848](evidence/esbuild-minify/test-req-hostname-js.strip-indent.txt) | [812](evidence/esbuild-minify/test-req-hostname-js.minify-whitespace.txt) | [811](evidence/esbuild-minify/test-req-hostname-js.minify.txt) | 20 of 20 | 20 of 20 | 20 of 20 | 20 of 20 |
| `test-req-ip-js` | [746](evidence/esbuild-minify/test-req-ip-js.raw.txt) | [656](evidence/esbuild-minify/test-req-ip-js.strip-indent.txt) | [602](evidence/esbuild-minify/test-req-ip-js.minify-whitespace.txt) | [601](evidence/esbuild-minify/test-req-ip-js.minify.txt) | 13 of 13 | 13 of 13 | 12 of 13 | 12 of 13 |
| `test-req-ips-js` | [412](evidence/esbuild-minify/test-req-ips-js.raw.txt) | [349](evidence/esbuild-minify/test-req-ips-js.strip-indent.txt) | [338](evidence/esbuild-minify/test-req-ips-js.minify-whitespace.txt) | [338](evidence/esbuild-minify/test-req-ips-js.minify.txt) | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `test-req-protocol-js` | [582](evidence/esbuild-minify/test-req-protocol-js.raw.txt) | [482](evidence/esbuild-minify/test-req-protocol-js.strip-indent.txt) | [467](evidence/esbuild-minify/test-req-protocol-js.minify-whitespace.txt) | [467](evidence/esbuild-minify/test-req-protocol-js.minify.txt) | 12 of 12 | 12 of 12 | 12 of 12 | 12 of 12 |
| `test-req-query-js` | [697](evidence/esbuild-minify/test-req-query-js.raw.txt) | [604](evidence/esbuild-minify/test-req-query-js.strip-indent.txt) | [562](evidence/esbuild-minify/test-req-query-js.minify-whitespace.txt) | [561](evidence/esbuild-minify/test-req-query-js.minify.txt) | 15 of 15 | 15 of 15 | 15 of 15 | 15 of 15 |
| `test-req-secure-js` | [583](evidence/esbuild-minify/test-req-secure-js.raw.txt) | [492](evidence/esbuild-minify/test-req-secure-js.strip-indent.txt) | [460](evidence/esbuild-minify/test-req-secure-js.minify-whitespace.txt) | [460](evidence/esbuild-minify/test-req-secure-js.minify.txt) | 11 of 11 | 11 of 11 | 11 of 11 | 11 of 11 |
| `test-req-subdomains-js` | [1,000](evidence/esbuild-minify/test-req-subdomains-js.raw.txt) | [833](evidence/esbuild-minify/test-req-subdomains-js.strip-indent.txt) | [800](evidence/esbuild-minify/test-req-subdomains-js.minify-whitespace.txt) | [800](evidence/esbuild-minify/test-req-subdomains-js.minify.txt) | 21 of 21 | 21 of 21 | 21 of 21 | 21 of 21 |
| `test-res-append-js` | [766](evidence/esbuild-minify/test-res-append-js.raw.txt) | [659](evidence/esbuild-minify/test-res-append-js.strip-indent.txt) | [594](evidence/esbuild-minify/test-res-append-js.minify-whitespace.txt) | [589](evidence/esbuild-minify/test-res-append-js.minify.txt) | 13 of 13 | 13 of 13 | 13 of 13 | 13 of 13 |
| `test-res-attachment-js` | [458](evidence/esbuild-minify/test-res-attachment-js.raw.txt) | [390](evidence/esbuild-minify/test-res-attachment-js.strip-indent.txt) | [401](evidence/esbuild-minify/test-res-attachment-js.minify-whitespace.txt) | [400](evidence/esbuild-minify/test-res-attachment-js.minify.txt) | 10 of 10 | 10 of 10 | 10 of 10 | 10 of 10 |
| `test-res-clearCookie-js` | [441](evidence/esbuild-minify/test-res-clearCookie-js.raw.txt) | [384](evidence/esbuild-minify/test-res-clearCookie-js.strip-indent.txt) | [372](evidence/esbuild-minify/test-res-clearCookie-js.minify-whitespace.txt) | [368](evidence/esbuild-minify/test-res-clearCookie-js.minify.txt) | 7 of 7 | 7 of 7 | 7 of 7 | 7 of 7 |
| `test-res-cookie-js` | [1,878](evidence/esbuild-minify/test-res-cookie-js.raw.txt) | [1,596](evidence/esbuild-minify/test-res-cookie-js.strip-indent.txt) | [1,491](evidence/esbuild-minify/test-res-cookie-js.minify-whitespace.txt) | [1,486](evidence/esbuild-minify/test-res-cookie-js.minify.txt) | 32 of 32 | 32 of 32 | 32 of 32 | 32 of 32 |
| `test-res-download-js` | [3,010](evidence/esbuild-minify/test-res-download-js.raw.txt) | [2,512](evidence/esbuild-minify/test-res-download-js.strip-indent.txt) | [2,283](evidence/esbuild-minify/test-res-download-js.minify-whitespace.txt) | [2,258](evidence/esbuild-minify/test-res-download-js.minify.txt) | 43 of 43 | 43 of 43 | 43 of 43 | 43 of 43 |
| `test-res-format-js` | [1,518](evidence/esbuild-minify/test-res-format-js.raw.txt) | [1,299](evidence/esbuild-minify/test-res-format-js.strip-indent.txt) | [1,208](evidence/esbuild-minify/test-res-format-js.minify-whitespace.txt) | [1,197](evidence/esbuild-minify/test-res-format-js.minify.txt) | 27 of 27 | 27 of 27 | 27 of 27 | 27 of 27 |
| `test-res-json-js` | [1,125](evidence/esbuild-minify/test-res-json-js.raw.txt) | [951](evidence/esbuild-minify/test-res-json-js.strip-indent.txt) | [911](evidence/esbuild-minify/test-res-json-js.minify-whitespace.txt) | [909](evidence/esbuild-minify/test-res-json-js.minify.txt) | 21 of 21 | 21 of 21 | 21 of 21 | 21 of 21 |
| `test-res-jsonp-js` | [2,403](evidence/esbuild-minify/test-res-jsonp-js.raw.txt) | [2,069](evidence/esbuild-minify/test-res-jsonp-js.strip-indent.txt) | [1,946](evidence/esbuild-minify/test-res-jsonp-js.minify-whitespace.txt) | [1,943](evidence/esbuild-minify/test-res-jsonp-js.minify.txt) | 38 of 38 | 38 of 38 | 38 of 38 | 38 of 38 |
| `test-res-location-js` | [2,096](evidence/esbuild-minify/test-res-location-js.raw.txt) | [1,784](evidence/esbuild-minify/test-res-location-js.strip-indent.txt) | [1,533](evidence/esbuild-minify/test-res-location-js.minify-whitespace.txt) | [1,422](evidence/esbuild-minify/test-res-location-js.minify.txt) | 41 of 41 | 41 of 41 | 33 of 41 | 30 of 41 |
| `test-res-redirect-js` | [1,492](evidence/esbuild-minify/test-res-redirect-js.raw.txt) | [1,261](evidence/esbuild-minify/test-res-redirect-js.strip-indent.txt) | [1,228](evidence/esbuild-minify/test-res-redirect-js.minify-whitespace.txt) | [1,212](evidence/esbuild-minify/test-res-redirect-js.minify.txt) | 27 of 27 | 27 of 27 | 27 of 27 | 27 of 27 |
| `test-res-render-js` | [2,230](evidence/esbuild-minify/test-res-render-js.raw.txt) | [1,920](evidence/esbuild-minify/test-res-render-js.strip-indent.txt) | [1,780](evidence/esbuild-minify/test-res-render-js.minify-whitespace.txt) | [1,755](evidence/esbuild-minify/test-res-render-js.minify.txt) | 28 of 28 | 28 of 28 | 28 of 28 | 28 of 28 |
| `test-res-send-js` | [3,480](evidence/esbuild-minify/test-res-send-js.raw.txt) | [2,930](evidence/esbuild-minify/test-res-send-js.strip-indent.txt) | [2,786](evidence/esbuild-minify/test-res-send-js.minify-whitespace.txt) | [2,748](evidence/esbuild-minify/test-res-send-js.minify.txt) | 48 of 48 | 48 of 48 | 48 of 48 | 48 of 48 |
| `test-res-sendFile-js` | [5,516](evidence/esbuild-minify/test-res-sendFile-js.raw.txt) | [4,604](evidence/esbuild-minify/test-res-sendFile-js.strip-indent.txt) | [4,135](evidence/esbuild-minify/test-res-sendFile-js.minify-whitespace.txt) | [4,101](evidence/esbuild-minify/test-res-sendFile-js.minify.txt) | 79 of 79 | 79 of 79 | 79 of 79 | 78 of 79 |
| `test-res-status-js` | [1,106](evidence/esbuild-minify/test-res-status-js.raw.txt) | [922](evidence/esbuild-minify/test-res-status-js.strip-indent.txt) | [824](evidence/esbuild-minify/test-res-status-js.minify-whitespace.txt) | [815](evidence/esbuild-minify/test-res-status-js.minify.txt) | 22 of 22 | 22 of 22 | 21 of 22 | 21 of 22 |
| `test-support-utils-js` | [500](evidence/esbuild-minify/test-support-utils-js.raw.txt) | [477](evidence/esbuild-minify/test-support-utils-js.strip-indent.txt) | [232](evidence/esbuild-minify/test-support-utils-js.minify-whitespace.txt) | [224](evidence/esbuild-minify/test-support-utils-js.minify.txt) | 21 of 21 | 21 of 21 | 10 of 21 | 10 of 21 |
| `test-utils-js` | [735](evidence/esbuild-minify/test-utils-js.raw.txt) | [680](evidence/esbuild-minify/test-utils-js.strip-indent.txt) | [656](evidence/esbuild-minify/test-utils-js.minify-whitespace.txt) | [656](evidence/esbuild-minify/test-utils-js.minify.txt) | 14 of 14 | 14 of 14 | 13 of 14 | 13 of 14 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

A number without a link belongs to a text that holds the e-mail address of a person, so the text is not published. Its size and its SHA-256 are in the JSON file, and `go run ./cmd/aibench run esbuild-minify` writes it to `.cache/withheld/esbuild-minify/` on your computer.

## Exact commands

| Item | raw | strip-indent | minify-whitespace | minify |
|---|---|---|---|---|
| `examples-auth-index-js` | <code>cat examples/auth/index.js</code> | <code>sed "s/^[[:space:]]&#42;//" examples/auth/index.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; examples/auth/index.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; examples/auth/index.js</code> |
| `examples-error-pages-index-js` | <code>cat examples/error-pages/index.js</code> | <code>sed "s/^[[:space:]]&#42;//" examples/error-pages/index.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; examples/error-pages/index.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; examples/error-pages/index.js</code> |
| `examples-mvc-index-js` | <code>cat examples/mvc/index.js</code> | <code>sed "s/^[[:space:]]&#42;//" examples/mvc/index.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; examples/mvc/index.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; examples/mvc/index.js</code> |
| `examples-mvc-lib-boot-js` | <code>cat examples/mvc/lib/boot.js</code> | <code>sed "s/^[[:space:]]&#42;//" examples/mvc/lib/boot.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; examples/mvc/lib/boot.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; examples/mvc/lib/boot.js</code> |
| `examples-resource-index-js` | <code>cat examples/resource/index.js</code> | <code>sed "s/^[[:space:]]&#42;//" examples/resource/index.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; examples/resource/index.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; examples/resource/index.js</code> |
| `examples-route-middleware-index-js` | <code>cat examples/route-middleware/index.js</code> | <code>sed "s/^[[:space:]]&#42;//" examples/route-middleware/index.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; examples/route-middleware/index.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; examples/route-middleware/index.js</code> |
| `examples-view-locals-index-js` | <code>cat examples/view-locals/index.js</code> | <code>sed "s/^[[:space:]]&#42;//" examples/view-locals/index.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; examples/view-locals/index.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; examples/view-locals/index.js</code> |
| `examples-web-service-index-js` | <code>cat examples/web-service/index.js</code> | <code>sed "s/^[[:space:]]&#42;//" examples/web-service/index.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; examples/web-service/index.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; examples/web-service/index.js</code> |
| `lib-application-js` | <code>cat lib/application.js</code> | <code>sed "s/^[[:space:]]&#42;//" lib/application.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; lib/application.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; lib/application.js</code> |
| `lib-express-js` | <code>cat lib/express.js</code> | <code>sed "s/^[[:space:]]&#42;//" lib/express.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; lib/express.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; lib/express.js</code> |
| `lib-request-js` | <code>cat lib/request.js</code> | <code>sed "s/^[[:space:]]&#42;//" lib/request.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; lib/request.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; lib/request.js</code> |
| `lib-response-js` | <code>cat lib/response.js</code> | <code>sed "s/^[[:space:]]&#42;//" lib/response.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; lib/response.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; lib/response.js</code> |
| `lib-utils-js` | <code>cat lib/utils.js</code> | <code>sed "s/^[[:space:]]&#42;//" lib/utils.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; lib/utils.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; lib/utils.js</code> |
| `lib-view-js` | <code>cat lib/view.js</code> | <code>sed "s/^[[:space:]]&#42;//" lib/view.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; lib/view.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; lib/view.js</code> |
| `test-Route-js` | <code>cat test/Route.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/Route.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/Route.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/Route.js</code> |
| `test-Router-js` | <code>cat test/Router.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/Router.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/Router.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/Router.js</code> |
| `test-acceptance-auth-js` | <code>cat test/acceptance/auth.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/acceptance/auth.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/acceptance/auth.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/acceptance/auth.js</code> |
| `test-acceptance-cookies-js` | <code>cat test/acceptance/cookies.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/acceptance/cookies.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/acceptance/cookies.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/acceptance/cookies.js</code> |
| `test-app-engine-js` | <code>cat test/app.engine.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/app.engine.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/app.engine.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/app.engine.js</code> |
| `test-app-js` | <code>cat test/app.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/app.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/app.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/app.js</code> |
| `test-app-listen-js` | <code>cat test/app.listen.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/app.listen.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/app.listen.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/app.listen.js</code> |
| `test-app-options-js` | <code>cat test/app.options.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/app.options.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/app.options.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/app.options.js</code> |
| `test-app-param-js` | <code>cat test/app.param.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/app.param.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/app.param.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/app.param.js</code> |
| `test-app-render-js` | <code>cat test/app.render.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/app.render.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/app.render.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/app.render.js</code> |
| `test-app-request-js` | <code>cat test/app.request.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/app.request.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/app.request.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/app.request.js</code> |
| `test-app-response-js` | <code>cat test/app.response.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/app.response.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/app.response.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/app.response.js</code> |
| `test-app-route-js` | <code>cat test/app.route.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/app.route.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/app.route.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/app.route.js</code> |
| `test-app-router-js` | <code>cat test/app.router.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/app.router.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/app.router.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/app.router.js</code> |
| `test-app-routes-error-js` | <code>cat test/app.routes.error.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/app.routes.error.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/app.routes.error.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/app.routes.error.js</code> |
| `test-app-use-js` | <code>cat test/app.use.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/app.use.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/app.use.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/app.use.js</code> |
| `test-config-js` | <code>cat test/config.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/config.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/config.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/config.js</code> |
| `test-express-json-js` | <code>cat test/express.json.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/express.json.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/express.json.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/express.json.js</code> |
| `test-express-raw-js` | <code>cat test/express.raw.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/express.raw.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/express.raw.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/express.raw.js</code> |
| `test-express-static-js` | <code>cat test/express.static.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/express.static.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/express.static.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/express.static.js</code> |
| `test-express-text-js` | <code>cat test/express.text.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/express.text.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/express.text.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/express.text.js</code> |
| `test-express-urlencoded-js` | <code>cat test/express.urlencoded.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/express.urlencoded.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/express.urlencoded.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/express.urlencoded.js</code> |
| `test-req-accepts-js` | <code>cat test/req.accepts.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/req.accepts.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/req.accepts.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/req.accepts.js</code> |
| `test-req-baseUrl-js` | <code>cat test/req.baseUrl.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/req.baseUrl.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/req.baseUrl.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/req.baseUrl.js</code> |
| `test-req-fresh-js` | <code>cat test/req.fresh.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/req.fresh.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/req.fresh.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/req.fresh.js</code> |
| `test-req-host-js` | <code>cat test/req.host.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/req.host.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/req.host.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/req.host.js</code> |
| `test-req-hostname-js` | <code>cat test/req.hostname.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/req.hostname.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/req.hostname.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/req.hostname.js</code> |
| `test-req-ip-js` | <code>cat test/req.ip.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/req.ip.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/req.ip.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/req.ip.js</code> |
| `test-req-ips-js` | <code>cat test/req.ips.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/req.ips.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/req.ips.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/req.ips.js</code> |
| `test-req-protocol-js` | <code>cat test/req.protocol.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/req.protocol.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/req.protocol.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/req.protocol.js</code> |
| `test-req-query-js` | <code>cat test/req.query.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/req.query.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/req.query.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/req.query.js</code> |
| `test-req-secure-js` | <code>cat test/req.secure.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/req.secure.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/req.secure.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/req.secure.js</code> |
| `test-req-subdomains-js` | <code>cat test/req.subdomains.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/req.subdomains.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/req.subdomains.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/req.subdomains.js</code> |
| `test-res-append-js` | <code>cat test/res.append.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/res.append.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/res.append.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/res.append.js</code> |
| `test-res-attachment-js` | <code>cat test/res.attachment.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/res.attachment.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/res.attachment.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/res.attachment.js</code> |
| `test-res-clearCookie-js` | <code>cat test/res.clearCookie.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/res.clearCookie.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/res.clearCookie.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/res.clearCookie.js</code> |
| `test-res-cookie-js` | <code>cat test/res.cookie.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/res.cookie.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/res.cookie.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/res.cookie.js</code> |
| `test-res-download-js` | <code>cat test/res.download.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/res.download.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/res.download.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/res.download.js</code> |
| `test-res-format-js` | <code>cat test/res.format.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/res.format.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/res.format.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/res.format.js</code> |
| `test-res-json-js` | <code>cat test/res.json.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/res.json.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/res.json.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/res.json.js</code> |
| `test-res-jsonp-js` | <code>cat test/res.jsonp.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/res.jsonp.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/res.jsonp.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/res.jsonp.js</code> |
| `test-res-location-js` | <code>cat test/res.location.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/res.location.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/res.location.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/res.location.js</code> |
| `test-res-redirect-js` | <code>cat test/res.redirect.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/res.redirect.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/res.redirect.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/res.redirect.js</code> |
| `test-res-render-js` | <code>cat test/res.render.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/res.render.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/res.render.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/res.render.js</code> |
| `test-res-send-js` | <code>cat test/res.send.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/res.send.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/res.send.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/res.send.js</code> |
| `test-res-sendFile-js` | <code>cat test/res.sendFile.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/res.sendFile.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/res.sendFile.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/res.sendFile.js</code> |
| `test-res-status-js` | <code>cat test/res.status.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/res.status.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/res.status.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/res.status.js</code> |
| `test-support-utils-js` | <code>cat test/support/utils.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/support/utils.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/support/utils.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/support/utils.js</code> |
| `test-utils-js` | <code>cat test/utils.js</code> | <code>sed "s/^[[:space:]]&#42;//" test/utils.js &#124; grep -v "^$"</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify-whitespace --log-level=warning &lt; test/utils.js</code> | <code>$INPUT_ESBUILD/package/bin/esbuild --minify --log-level=warning &lt; test/utils.js</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| esbuild | https://registry.npmjs.org/@esbuild/linux-x64/-/linux-x64-0.28.2.tgz | `9573bb2233aab0f9ea7647d5cca9726113cc1768de61d66b17267f4db84488f6` |
| express | https://github.com/expressjs/express | `dbac741a49a5a64336b70c06e85c2e2706e36336` |
