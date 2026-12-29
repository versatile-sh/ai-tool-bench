# Our short web page form on pages of documentation and of applications

**The idea.** Turn a page into text before an agent reads it, with our short form and with html-to-markdown.

**Question.** When a person pastes a web page, how much shorter is our short form than the HTML, and what does it leave out, next to html-to-markdown?

## How this test is built

|  |  |
|---|---|
| **Test** | Web page reading |
| **Jobs** | 63 documentation pages from seven sites and 16 application pages with form fields |
| **Runs** | 3 per item and side; one different byte stops the case |
| **Agent** | none: the tool runs directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Those facts still visible. Code examples, tables and the state of a box are not checked. |
| **Who judges** | a program: it looks for titles, external links, the first words of each paragraph, for Python the documented names, and what form fields hold |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | The 63 documentation pages of the test of html-to-markdown, and the 16 application pages with form fields of the test of saved pages, unchanged. Checked: titles, the first plain words of each paragraph, external links, for Python the documented names, and what form fields hold: values, hints and the texts of options. A text is compared up to its first HTML entity, backtick or parenthesis. Code examples, tables, which option is chosen and which box is on are not checked. The program is ours and becomes public with Setsuzoku 0.3.0; until then nobody else can download it, and it can be built from commit bddcdcc95f24b04154425aaceaef0a20a7d55137 of Setsuzoku, folder flavors/src/bin/page. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 2,397 of 2,397 (100.0%) | 661,154 | the reference | 658,751 | the reference | 2,374,427 | the reference |
| page | information still visible: 2,384 of 2,397 (99.5%) | 202,811 | -78.0% (-84.4% to -72.4%) | 202,894 | -78.0% (-84.4% to -72.4%) | 744,453 | -81.1% (-85.4% to -74.6%) |
| html2markdown | information still visible: 2,211 of 2,397 (92.2%) | 157,513 | -85.3% (-89.9% to -81.5%) | 157,921 | -85.2% (-89.9% to -81.4%) | 592,843 | -87.5% (-90.6% to -83.2%) |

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

### page vs raw

**Thesis.** Our short form is much shorter than the HTML and keeps the texts, the links and what form fields hold.

**Verdict: shorter page in most examples, but information is missing.**

**Quality first**

- information still visible: 2,384 of 2,397 (99.5%), against 2,397 of 2,397 (100.0%); difference -0.5 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -78.0%; 95% interval: -84.4% to -72.4%
- better in 22 items, worse in 1, equal in 0; a fair coin would split 23 items at least this unevenly with probability < 0.0001
- same exit code as the original in 79 of 79
- tokens_cl100k: -78.0% (-84.4% to -72.4%), shorter page
- bytes: -81.1% (-85.4% to -74.6%), shorter page

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 23 of 23 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- count tokens with a second counter: improves
- ask all 2 questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -72.4%).

**What this test could have seen on tokens:** a real change of -46.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 questions at once.

### page vs html2markdown

**Thesis.** Our short form is shorter than the Markdown of html-to-markdown.

**Verdict: longer page in most examples and information is missing.**

**Quality first**

- information still visible: 2,384 of 2,397 (99.5%), against 2,211 of 2,397 (92.2%); difference +7.2 points, everything counted: worse

**Evidence for the thesis**

- same exit code as the original in 79 of 79

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- tokens: typically +49.5%; 95% interval: +26.5% to +164.8%
- better in 1 items, worse in 22, equal in 0; a fair coin would split 23 items at least this unevenly with probability < 0.0001
- tokens_cl100k: +48.9% (+26.0% to +162.6%), longer page
- bytes: +50.9% (+29.4% to +139.7%), longer page

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 23 of 23 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- count tokens with a second counter: worsens
- ask all 2 questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at +26.5%).

**What this test could have seen on tokens:** a real change of -65.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| page vs raw | information still visible | 2,397 of 2,397 (100.0%) | 2,384 of 2,397 (99.5%) | -0.5 points, everything counted | 0 / 13 / 2,384 | everything counted | **worse** |
| page vs html2markdown | information still visible | 2,211 of 2,397 (92.2%) | 2,384 of 2,397 (99.5%) | +7.2 points, everything counted | 181 / 8 / 2,208 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| page vs raw | tokens | 661,154 | 202,811 | -69.3% | -77.8% | -78.0% | -84.4% to -72.4% | 22 / 1 / 0 | < 0.0001 | 0 | shorter page |
| page vs raw | tokens_cl100k | 658,751 | 202,894 | -69.2% | -77.9% | -78.0% | -84.4% to -72.4% | 22 / 1 / 0 | < 0.0001 | 0 | shorter page |
| page vs raw | bytes | 2,374,427 | 744,453 | -68.6% | -84.6% | -81.1% | -85.4% to -74.6% | 22 / 1 / 0 | < 0.0001 | 0 | shorter page |
| page vs html2markdown | tokens | 157,513 | 202,811 | +28.8% | +21.5% | +49.5% | +26.5% to +164.8% | 1 / 22 / 0 | < 0.0001 | 0 | longer page |
| page vs html2markdown | tokens_cl100k | 157,921 | 202,894 | +28.5% | +22.0% | +48.9% | +26.0% to +162.6% | 1 / 22 / 0 | < 0.0001 | 0 | longer page |
| page vs html2markdown | bytes | 592,843 | 744,453 | +25.6% | +26.0% | +50.9% | +29.4% to +139.7% | 0 / 23 / 0 | < 0.0001 | 0 | longer page |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | page | html2markdown | raw: facts | page: facts | html2markdown: facts |
|---|---|---|---|---|---|---|
| `aifc` | [3,979](evidence/flavors-page/aifc.raw.txt) | [1,055](evidence/flavors-page/aifc.page.txt) | [789](evidence/flavors-page/aifc.html2markdown.txt) | 9 of 9 | 9 of 9 | 7 of 9 |
| `asyncio-platforms` | [6,717](evidence/flavors-page/asyncio-platforms.raw.txt) | [2,220](evidence/flavors-page/asyncio-platforms.page.txt) | [2,001](evidence/flavors-page/asyncio-platforms.html2markdown.txt) | 17 of 17 | 17 of 17 | 15 of 17 |
| `binary` | [5,234](evidence/flavors-page/binary.raw.txt) | [1,591](evidence/flavors-page/binary.page.txt) | [1,358](evidence/flavors-page/binary.html2markdown.txt) | 9 of 9 | 9 of 9 | 7 of 9 |
| `cmdline` | [6,172](evidence/flavors-page/cmdline.raw.txt) | [1,805](evidence/flavors-page/cmdline.page.txt) | [1,544](evidence/flavors-page/cmdline.html2markdown.txt) | 8 of 8 | 8 of 8 | 6 of 8 |
| `concurrent` | [3,825](evidence/flavors-page/concurrent.raw.txt) | [959](evidence/flavors-page/concurrent.page.txt) | [730](evidence/flavors-page/concurrent.html2markdown.txt) | 7 of 7 | 7 of 7 | 5 of 7 |
| `crypto` | [4,693](evidence/flavors-page/crypto.raw.txt) | [1,317](evidence/flavors-page/crypto.page.txt) | [1,077](evidence/flavors-page/crypto.html2markdown.txt) | 6 of 6 | 6 of 6 | 4 of 6 |
| `distutils` | [4,039](evidence/flavors-page/distutils.raw.txt) | [1,067](evidence/flavors-page/distutils.page.txt) | [807](evidence/flavors-page/distutils.html2markdown.txt) | 10 of 10 | 10 of 10 | 8 of 10 |
| `filesys` | [5,776](evidence/flavors-page/filesys.raw.txt) | [1,699](evidence/flavors-page/filesys.page.txt) | [1,465](evidence/flavors-page/filesys.html2markdown.txt) | 10 of 10 | 9 of 10 | 7 of 10 |
| `grp` | [5,193](evidence/flavors-page/grp.raw.txt) | [1,387](evidence/flavors-page/grp.page.txt) | [1,119](evidence/flavors-page/grp.html2markdown.txt) | 31 of 31 | 30 of 31 | 25 of 31 |
| `imghdr` | [4,124](evidence/flavors-page/imghdr.raw.txt) | [1,115](evidence/flavors-page/imghdr.page.txt) | [854](evidence/flavors-page/imghdr.html2markdown.txt) | 13 of 13 | 13 of 13 | 11 of 13 |
| `language` | [5,577](evidence/flavors-page/language.raw.txt) | [1,590](evidence/flavors-page/language.page.txt) | [1,355](evidence/flavors-page/language.html2markdown.txt) | 8 of 8 | 8 of 8 | 6 of 8 |
| `modulefinder` | [7,687](evidence/flavors-page/modulefinder.raw.txt) | [1,850](evidence/flavors-page/modulefinder.page.txt) | [1,581](evidence/flavors-page/modulefinder.html2markdown.txt) | 22 of 22 | 22 of 22 | 20 of 22 |
| `nis` | [4,027](evidence/flavors-page/nis.raw.txt) | [1,062](evidence/flavors-page/nis.page.txt) | [798](evidence/flavors-page/nis.html2markdown.txt) | 9 of 9 | 9 of 9 | 7 of 9 |
| `pickletools` | [7,140](evidence/flavors-page/pickletools.raw.txt) | [2,071](evidence/flavors-page/pickletools.page.txt) | [1,795](evidence/flavors-page/pickletools.html2markdown.txt) | 30 of 30 | 30 of 30 | 28 of 30 |
| `pyclbr` | [7,558](evidence/flavors-page/pyclbr.raw.txt) | [2,372](evidence/flavors-page/pyclbr.page.txt) | [1,934](evidence/flavors-page/pyclbr.html2markdown.txt) | 37 of 37 | 37 of 37 | 35 of 37 |
| `security_warnings` | [5,302](evidence/flavors-page/security_warnings.raw.txt) | [1,613](evidence/flavors-page/security_warnings.page.txt) | [1,371](evidence/flavors-page/security_warnings.html2markdown.txt) | 9 of 9 | 9 of 9 | 7 of 9 |
| `sunau` | [4,008](evidence/flavors-page/sunau.raw.txt) | [1,044](evidence/flavors-page/sunau.page.txt) | [783](evidence/flavors-page/sunau.html2markdown.txt) | 9 of 9 | 9 of 9 | 7 of 9 |
| `termios` | [8,448](evidence/flavors-page/termios.raw.txt) | [2,265](evidence/flavors-page/termios.page.txt) | [1,954](evidence/flavors-page/termios.html2markdown.txt) | 34 of 34 | 33 of 34 | 31 of 34 |
| `tkinter-font` | [7,057](evidence/flavors-page/tkinter-font.raw.txt) | [1,888](evidence/flavors-page/tkinter-font.page.txt) | [1,587](evidence/flavors-page/tkinter-font.html2markdown.txt) | 35 of 35 | 35 of 35 | 33 of 35 |
| `urllib-error` | [6,146](evidence/flavors-page/urllib-error.raw.txt) | [1,745](evidence/flavors-page/urllib-error.page.txt) | [1,429](evidence/flavors-page/urllib-error.html2markdown.txt) | 28 of 28 | 27 of 28 | 25 of 28 |
| `winsound` | [8,306](evidence/flavors-page/winsound.raw.txt) | [2,407](evidence/flavors-page/winsound.page.txt) | [2,049](evidence/flavors-page/winsound.html2markdown.txt) | 43 of 43 | 42 of 43 | 40 of 43 |
| `httpx_1` | [16,248](evidence/flavors-page/httpx_1.raw.txt) | [2,651](evidence/flavors-page/httpx_1.page.txt) | [2,331](evidence/flavors-page/httpx_1.html2markdown.txt) | 29 of 29 | 29 of 29 | 28 of 29 |
| `httpx_2` | [9,482](evidence/flavors-page/httpx_2.raw.txt) | [1,184](evidence/flavors-page/httpx_2.page.txt) | [897](evidence/flavors-page/httpx_2.html2markdown.txt) | 17 of 17 | 17 of 17 | 16 of 17 |
| `httpx_3` | [10,619](evidence/flavors-page/httpx_3.raw.txt) | [1,734](evidence/flavors-page/httpx_3.page.txt) | [1,404](evidence/flavors-page/httpx_3.html2markdown.txt) | 24 of 24 | 24 of 24 | 23 of 24 |
| `httpx_4` | [23,883](evidence/flavors-page/httpx_4.raw.txt) | [4,535](evidence/flavors-page/httpx_4.page.txt) | [4,113](evidence/flavors-page/httpx_4.html2markdown.txt) | 64 of 64 | 64 of 64 | 63 of 64 |
| `httpx_5` | [15,084](evidence/flavors-page/httpx_5.raw.txt) | [3,543](evidence/flavors-page/httpx_5.page.txt) | [3,126](evidence/flavors-page/httpx_5.html2markdown.txt) | 69 of 69 | 69 of 69 | 68 of 69 |
| `httpx_6` | [12,519](evidence/flavors-page/httpx_6.raw.txt) | [1,776](evidence/flavors-page/httpx_6.page.txt) | [1,582](evidence/flavors-page/httpx_6.html2markdown.txt) | 45 of 45 | 45 of 45 | 44 of 45 |
| `httpx_7` | [25,251](evidence/flavors-page/httpx_7.raw.txt) | [4,826](evidence/flavors-page/httpx_7.page.txt) | [4,435](evidence/flavors-page/httpx_7.html2markdown.txt) | 66 of 66 | 66 of 66 | 65 of 66 |
| `bytes_1` | [1,061](evidence/flavors-page/bytes_1.raw.txt) | [255](evidence/flavors-page/bytes_1.page.txt) | [226](evidence/flavors-page/bytes_1.html2markdown.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `bytes_2` | [1,799](evidence/flavors-page/bytes_2.raw.txt) | [618](evidence/flavors-page/bytes_2.page.txt) | [564](evidence/flavors-page/bytes_2.html2markdown.txt) | 5 of 5 | 5 of 5 | 5 of 5 |
| `bytes_3` | [19,054](evidence/flavors-page/bytes_3.raw.txt) | [10,155](evidence/flavors-page/bytes_3.page.txt) | [9,874](evidence/flavors-page/bytes_3.html2markdown.txt) | 76 of 76 | 76 of 76 | 76 of 76 |
| `bytes_4` | [19,522](evidence/flavors-page/bytes_4.raw.txt) | [9,740](evidence/flavors-page/bytes_4.page.txt) | [9,551](evidence/flavors-page/bytes_4.html2markdown.txt) | 124 of 124 | 124 of 124 | 124 of 124 |
| `bytes_5` | [18,356](evidence/flavors-page/bytes_5.raw.txt) | [9,880](evidence/flavors-page/bytes_5.page.txt) | [9,765](evidence/flavors-page/bytes_5.html2markdown.txt) | 62 of 62 | 62 of 62 | 62 of 62 |
| `bytes_6` | [11,706](evidence/flavors-page/bytes_6.raw.txt) | [6,066](evidence/flavors-page/bytes_6.page.txt) | [5,943](evidence/flavors-page/bytes_6.html2markdown.txt) | 83 of 83 | 83 of 83 | 83 of 83 |
| `bytes_7` | [2,657](evidence/flavors-page/bytes_7.raw.txt) | [1,103](evidence/flavors-page/bytes_7.page.txt) | [1,062](evidence/flavors-page/bytes_7.html2markdown.txt) | 12 of 12 | 12 of 12 | 12 of 12 |
| `guice_1` | [24,373](evidence/flavors-page/guice_1.raw.txt) | [11,647](evidence/flavors-page/guice_1.page.txt) | [11,902](evidence/flavors-page/guice_1.html2markdown.txt) | 8 of 8 | 8 of 8 | 6 of 8 |
| `guice_2` | [3,474](evidence/flavors-page/guice_2.raw.txt) | [1,288](evidence/flavors-page/guice_2.page.txt) | [1,008](evidence/flavors-page/guice_2.html2markdown.txt) | 4 of 4 | 4 of 4 | 2 of 4 |
| `guice_3` | [2,220](evidence/flavors-page/guice_3.raw.txt) | [720](evidence/flavors-page/guice_3.page.txt) | [498](evidence/flavors-page/guice_3.html2markdown.txt) | 4 of 4 | 4 of 4 | 2 of 4 |
| `guice_4` | [2,489](evidence/flavors-page/guice_4.raw.txt) | [874](evidence/flavors-page/guice_4.page.txt) | [512](evidence/flavors-page/guice_4.html2markdown.txt) | 12 of 12 | 12 of 12 | 4 of 12 |
| `guice_5` | [1,962](evidence/flavors-page/guice_5.raw.txt) | [678](evidence/flavors-page/guice_5.page.txt) | [389](evidence/flavors-page/guice_5.html2markdown.txt) | 11 of 11 | 11 of 11 | 3 of 11 |
| `guice_6` | [2,186](evidence/flavors-page/guice_6.raw.txt) | [676](evidence/flavors-page/guice_6.page.txt) | [558](evidence/flavors-page/guice_6.html2markdown.txt) | 5 of 5 | 5 of 5 | 3 of 5 |
| `guice_7` | [2,086](evidence/flavors-page/guice_7.raw.txt) | [638](evidence/flavors-page/guice_7.page.txt) | [441](evidence/flavors-page/guice_7.html2markdown.txt) | 4 of 4 | 4 of 4 | 2 of 4 |
| `jest_1` | [13,442](evidence/flavors-page/jest_1.raw.txt) | [4,057](evidence/flavors-page/jest_1.page.txt) | [4,059](evidence/flavors-page/jest_1.html2markdown.txt) | 54 of 54 | 54 of 54 | 53 of 54 |
| `jest_2` | [32,972](evidence/flavors-page/jest_2.raw.txt) | [7,445](evidence/flavors-page/jest_2.page.txt) | [7,501](evidence/flavors-page/jest_2.html2markdown.txt) | 138 of 138 | 138 of 138 | 137 of 138 |
| `jest_3` | [4,792](evidence/flavors-page/jest_3.raw.txt) | [1,245](evidence/flavors-page/jest_3.page.txt) | [1,222](evidence/flavors-page/jest_3.html2markdown.txt) | 13 of 13 | 13 of 13 | 12 of 13 |
| `jest_4` | [13,674](evidence/flavors-page/jest_4.raw.txt) | [4,240](evidence/flavors-page/jest_4.page.txt) | [4,256](evidence/flavors-page/jest_4.html2markdown.txt) | 56 of 56 | 56 of 56 | 55 of 56 |
| `jest_5` | [7,582](evidence/flavors-page/jest_5.raw.txt) | [2,319](evidence/flavors-page/jest_5.page.txt) | [2,239](evidence/flavors-page/jest_5.html2markdown.txt) | 34 of 34 | 34 of 34 | 33 of 34 |
| `jest_6` | [5,747](evidence/flavors-page/jest_6.raw.txt) | [1,666](evidence/flavors-page/jest_6.page.txt) | [1,988](evidence/flavors-page/jest_6.html2markdown.txt) | 19 of 19 | 19 of 19 | 18 of 19 |
| `jest_7` | [5,125](evidence/flavors-page/jest_7.raw.txt) | [1,732](evidence/flavors-page/jest_7.page.txt) | [1,698](evidence/flavors-page/jest_7.html2markdown.txt) | 23 of 23 | 23 of 23 | 22 of 23 |
| `jekyll_1` | [5,040](evidence/flavors-page/jekyll_1.raw.txt) | [1,552](evidence/flavors-page/jekyll_1.page.txt) | [1,264](evidence/flavors-page/jekyll_1.html2markdown.txt) | 55 of 55 | 54 of 55 | 54 of 55 |
| `jekyll_2` | [10,460](evidence/flavors-page/jekyll_2.raw.txt) | [3,474](evidence/flavors-page/jekyll_2.page.txt) | [3,128](evidence/flavors-page/jekyll_2.html2markdown.txt) | 159 of 159 | 157 of 159 | 158 of 159 |
| `jekyll_3` | [5,809](evidence/flavors-page/jekyll_3.raw.txt) | [2,579](evidence/flavors-page/jekyll_3.page.txt) | [2,352](evidence/flavors-page/jekyll_3.html2markdown.txt) | 93 of 93 | 92 of 93 | 92 of 93 |
| `jekyll_4` | [3,734](evidence/flavors-page/jekyll_4.raw.txt) | [984](evidence/flavors-page/jekyll_4.page.txt) | [751](evidence/flavors-page/jekyll_4.html2markdown.txt) | 42 of 42 | 41 of 42 | 41 of 42 |
| `jekyll_5` | [3,534](evidence/flavors-page/jekyll_5.raw.txt) | [856](evidence/flavors-page/jekyll_5.page.txt) | [630](evidence/flavors-page/jekyll_5.html2markdown.txt) | 39 of 39 | 38 of 39 | 38 of 39 |
| `jekyll_6` | [5,301](evidence/flavors-page/jekyll_6.raw.txt) | [1,910](evidence/flavors-page/jekyll_6.page.txt) | [1,650](evidence/flavors-page/jekyll_6.html2markdown.txt) | 70 of 70 | 69 of 70 | 69 of 70 |
| `jekyll_7` | [6,439](evidence/flavors-page/jekyll_7.raw.txt) | [2,064](evidence/flavors-page/jekyll_7.page.txt) | [1,809](evidence/flavors-page/jekyll_7.html2markdown.txt) | 56 of 56 | 55 of 56 | 55 of 56 |
| `guidelines_1` | [2,657](evidence/flavors-page/guidelines_1.raw.txt) | [583](evidence/flavors-page/guidelines_1.page.txt) | [492](evidence/flavors-page/guidelines_1.html2markdown.txt) | 8 of 8 | 8 of 8 | 7 of 8 |
| `guidelines_2` | [5,264](evidence/flavors-page/guidelines_2.raw.txt) | [2,325](evidence/flavors-page/guidelines_2.page.txt) | [1,902](evidence/flavors-page/guidelines_2.html2markdown.txt) | 3 of 3 | 3 of 3 | 2 of 3 |
| `guidelines_3` | [3,675](evidence/flavors-page/guidelines_3.raw.txt) | [1,067](evidence/flavors-page/guidelines_3.page.txt) | [990](evidence/flavors-page/guidelines_3.html2markdown.txt) | 21 of 21 | 21 of 21 | 20 of 21 |
| `guidelines_4` | [2,662](evidence/flavors-page/guidelines_4.raw.txt) | [573](evidence/flavors-page/guidelines_4.page.txt) | [482](evidence/flavors-page/guidelines_4.html2markdown.txt) | 11 of 11 | 11 of 11 | 10 of 11 |
| `guidelines_5` | [2,653](evidence/flavors-page/guidelines_5.raw.txt) | [583](evidence/flavors-page/guidelines_5.page.txt) | [492](evidence/flavors-page/guidelines_5.html2markdown.txt) | 8 of 8 | 8 of 8 | 7 of 8 |
| `guidelines_6` | [4,461](evidence/flavors-page/guidelines_6.raw.txt) | [1,616](evidence/flavors-page/guidelines_6.page.txt) | [1,543](evidence/flavors-page/guidelines_6.html2markdown.txt) | 15 of 15 | 15 of 15 | 14 of 15 |
| `guidelines_7` | [3,713](evidence/flavors-page/guidelines_7.raw.txt) | [1,250](evidence/flavors-page/guidelines_7.page.txt) | [1,167](evidence/flavors-page/guidelines_7.html2markdown.txt) | 22 of 22 | 22 of 22 | 21 of 22 |
| `saved-admin-one` | [31,375](evidence/flavors-page/saved-admin-one.raw.txt) | [576](evidence/flavors-page/saved-admin-one.page.txt) | [474](evidence/flavors-page/saved-admin-one.html2markdown.txt) | 17 of 17 | 17 of 17 | 15 of 17 |
| `saved-adminlte` | [12,853](evidence/flavors-page/saved-adminlte.raw.txt) | [1,995](evidence/flavors-page/saved-adminlte.page.txt) | [1,664](evidence/flavors-page/saved-adminlte.html2markdown.txt) | 69 of 69 | 69 of 69 | 69 of 69 |
| `saved-arfa` | [4,031](evidence/flavors-page/saved-arfa.raw.txt) | [788](evidence/flavors-page/saved-arfa.page.txt) | [660](evidence/flavors-page/saved-arfa.html2markdown.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `saved-atrana` | [3,792](evidence/flavors-page/saved-atrana.raw.txt) | [913](evidence/flavors-page/saved-atrana.page.txt) | [790](evidence/flavors-page/saved-atrana.html2markdown.txt) | 11 of 11 | 11 of 11 | 8 of 11 |
| `saved-azzara` | [8,250](evidence/flavors-page/saved-azzara.raw.txt) | [1,834](evidence/flavors-page/saved-azzara.page.txt) | [1,098](evidence/flavors-page/saved-azzara.html2markdown.txt) | 24 of 24 | 24 of 24 | 18 of 24 |
| `saved-bootflat` | [12,655](evidence/flavors-page/saved-bootflat.raw.txt) | [2,881](evidence/flavors-page/saved-bootflat.page.txt) | [1,542](evidence/flavors-page/saved-bootflat.html2markdown.txt) | 52 of 52 | 52 of 52 | 40 of 52 |
| `saved-coreui` | 28,250 | 28,262 | 1,743 | 40 of 40 | 40 of 40 | 32 of 40 |
| `saved-deskapp` | [7,518](evidence/flavors-page/saved-deskapp.raw.txt) | [1,661](evidence/flavors-page/saved-deskapp.page.txt) | [1,397](evidence/flavors-page/saved-deskapp.html2markdown.txt) | 3 of 3 | 3 of 3 | 3 of 3 |
| `saved-label` | 5,703 | 1,072 | [611](evidence/flavors-page/saved-label.html2markdown.txt) | 26 of 26 | 26 of 26 | 16 of 26 |
| `saved-sb-admin` | [4,901](evidence/flavors-page/saved-sb-admin.raw.txt) | [1,074](evidence/flavors-page/saved-sb-admin.page.txt) | [719](evidence/flavors-page/saved-sb-admin.html2markdown.txt) | 15 of 15 | 15 of 15 | 8 of 15 |
| `saved-shards` | [8,450](evidence/flavors-page/saved-shards.raw.txt) | [1,552](evidence/flavors-page/saved-shards.page.txt) | [854](evidence/flavors-page/saved-shards.html2markdown.txt) | 20 of 20 | 20 of 20 | 10 of 20 |
| `saved-sleek` | 13,791 | 2,761 | 2,470 | 27 of 27 | 27 of 27 | 20 of 27 |
| `saved-sneat` | [10,193](evidence/flavors-page/saved-sneat.raw.txt) | [1,689](evidence/flavors-page/saved-sneat.page.txt) | [1,482](evidence/flavors-page/saved-sneat.html2markdown.txt) | 4 of 4 | 4 of 4 | 3 of 4 |
| `saved-spur` | [3,555](evidence/flavors-page/saved-spur.raw.txt) | [794](evidence/flavors-page/saved-spur.page.txt) | [333](evidence/flavors-page/saved-spur.html2markdown.txt) | 12 of 12 | 12 of 12 | 7 of 12 |
| `saved-startmin` | [3,782](evidence/flavors-page/saved-startmin.raw.txt) | [870](evidence/flavors-page/saved-startmin.page.txt) | [511](evidence/flavors-page/saved-startmin.html2markdown.txt) | 15 of 15 | 15 of 15 | 8 of 15 |
| `saved-voler` | [6,280](evidence/flavors-page/saved-voler.raw.txt) | [1,260](evidence/flavors-page/saved-voler.page.txt) | [989](evidence/flavors-page/saved-voler.html2markdown.txt) | 13 of 13 | 13 of 13 | 9 of 13 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

A number without a link belongs to a text that holds the e-mail address of a person, so the text is not published. Its size and its SHA-256 are in the JSON file, and `go run ./cmd/aibench run flavors-page` writes it to `.cache/withheld/flavors-page/` on your computer.

## Exact commands

| Item | raw | page | html2markdown |
|---|---|---|---|
| `aifc` | <code>cat python-3.13.7-docs-html/library/aifc.html</code> | <code>page &lt; python-3.13.7-docs-html/library/aifc.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/aifc.html</code> |
| `asyncio-platforms` | <code>cat python-3.13.7-docs-html/library/asyncio-platforms.html</code> | <code>page &lt; python-3.13.7-docs-html/library/asyncio-platforms.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/asyncio-platforms.html</code> |
| `binary` | <code>cat python-3.13.7-docs-html/library/binary.html</code> | <code>page &lt; python-3.13.7-docs-html/library/binary.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/binary.html</code> |
| `cmdline` | <code>cat python-3.13.7-docs-html/library/cmdline.html</code> | <code>page &lt; python-3.13.7-docs-html/library/cmdline.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/cmdline.html</code> |
| `concurrent` | <code>cat python-3.13.7-docs-html/library/concurrent.html</code> | <code>page &lt; python-3.13.7-docs-html/library/concurrent.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/concurrent.html</code> |
| `crypto` | <code>cat python-3.13.7-docs-html/library/crypto.html</code> | <code>page &lt; python-3.13.7-docs-html/library/crypto.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/crypto.html</code> |
| `distutils` | <code>cat python-3.13.7-docs-html/library/distutils.html</code> | <code>page &lt; python-3.13.7-docs-html/library/distutils.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/distutils.html</code> |
| `filesys` | <code>cat python-3.13.7-docs-html/library/filesys.html</code> | <code>page &lt; python-3.13.7-docs-html/library/filesys.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/filesys.html</code> |
| `grp` | <code>cat python-3.13.7-docs-html/library/grp.html</code> | <code>page &lt; python-3.13.7-docs-html/library/grp.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/grp.html</code> |
| `imghdr` | <code>cat python-3.13.7-docs-html/library/imghdr.html</code> | <code>page &lt; python-3.13.7-docs-html/library/imghdr.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/imghdr.html</code> |
| `language` | <code>cat python-3.13.7-docs-html/library/language.html</code> | <code>page &lt; python-3.13.7-docs-html/library/language.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/language.html</code> |
| `modulefinder` | <code>cat python-3.13.7-docs-html/library/modulefinder.html</code> | <code>page &lt; python-3.13.7-docs-html/library/modulefinder.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/modulefinder.html</code> |
| `nis` | <code>cat python-3.13.7-docs-html/library/nis.html</code> | <code>page &lt; python-3.13.7-docs-html/library/nis.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/nis.html</code> |
| `pickletools` | <code>cat python-3.13.7-docs-html/library/pickletools.html</code> | <code>page &lt; python-3.13.7-docs-html/library/pickletools.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/pickletools.html</code> |
| `pyclbr` | <code>cat python-3.13.7-docs-html/library/pyclbr.html</code> | <code>page &lt; python-3.13.7-docs-html/library/pyclbr.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/pyclbr.html</code> |
| `security_warnings` | <code>cat python-3.13.7-docs-html/library/security_warnings.html</code> | <code>page &lt; python-3.13.7-docs-html/library/security_warnings.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/security_warnings.html</code> |
| `sunau` | <code>cat python-3.13.7-docs-html/library/sunau.html</code> | <code>page &lt; python-3.13.7-docs-html/library/sunau.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/sunau.html</code> |
| `termios` | <code>cat python-3.13.7-docs-html/library/termios.html</code> | <code>page &lt; python-3.13.7-docs-html/library/termios.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/termios.html</code> |
| `tkinter-font` | <code>cat python-3.13.7-docs-html/library/tkinter.font.html</code> | <code>page &lt; python-3.13.7-docs-html/library/tkinter.font.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/tkinter.font.html</code> |
| `urllib-error` | <code>cat python-3.13.7-docs-html/library/urllib.error.html</code> | <code>page &lt; python-3.13.7-docs-html/library/urllib.error.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/urllib.error.html</code> |
| `winsound` | <code>cat python-3.13.7-docs-html/library/winsound.html</code> | <code>page &lt; python-3.13.7-docs-html/library/winsound.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/winsound.html</code> |
| `httpx_1` | <code>cat /inputs/httpx_1/httpx_1</code> | <code>page &lt; /inputs/httpx_1/httpx_1</code> | <code>html2markdown &lt; /inputs/httpx_1/httpx_1</code> |
| `httpx_2` | <code>cat /inputs/httpx_2/httpx_2</code> | <code>page &lt; /inputs/httpx_2/httpx_2</code> | <code>html2markdown &lt; /inputs/httpx_2/httpx_2</code> |
| `httpx_3` | <code>cat /inputs/httpx_3/httpx_3</code> | <code>page &lt; /inputs/httpx_3/httpx_3</code> | <code>html2markdown &lt; /inputs/httpx_3/httpx_3</code> |
| `httpx_4` | <code>cat /inputs/httpx_4/httpx_4</code> | <code>page &lt; /inputs/httpx_4/httpx_4</code> | <code>html2markdown &lt; /inputs/httpx_4/httpx_4</code> |
| `httpx_5` | <code>cat /inputs/httpx_5/httpx_5</code> | <code>page &lt; /inputs/httpx_5/httpx_5</code> | <code>html2markdown &lt; /inputs/httpx_5/httpx_5</code> |
| `httpx_6` | <code>cat /inputs/httpx_6/httpx_6</code> | <code>page &lt; /inputs/httpx_6/httpx_6</code> | <code>html2markdown &lt; /inputs/httpx_6/httpx_6</code> |
| `httpx_7` | <code>cat /inputs/httpx_7/httpx_7</code> | <code>page &lt; /inputs/httpx_7/httpx_7</code> | <code>html2markdown &lt; /inputs/httpx_7/httpx_7</code> |
| `bytes_1` | <code>cat /inputs/bytes_1/bytes_1</code> | <code>page &lt; /inputs/bytes_1/bytes_1</code> | <code>html2markdown &lt; /inputs/bytes_1/bytes_1</code> |
| `bytes_2` | <code>cat /inputs/bytes_2/bytes_2</code> | <code>page &lt; /inputs/bytes_2/bytes_2</code> | <code>html2markdown &lt; /inputs/bytes_2/bytes_2</code> |
| `bytes_3` | <code>cat /inputs/bytes_3/bytes_3</code> | <code>page &lt; /inputs/bytes_3/bytes_3</code> | <code>html2markdown &lt; /inputs/bytes_3/bytes_3</code> |
| `bytes_4` | <code>cat /inputs/bytes_4/bytes_4</code> | <code>page &lt; /inputs/bytes_4/bytes_4</code> | <code>html2markdown &lt; /inputs/bytes_4/bytes_4</code> |
| `bytes_5` | <code>cat /inputs/bytes_5/bytes_5</code> | <code>page &lt; /inputs/bytes_5/bytes_5</code> | <code>html2markdown &lt; /inputs/bytes_5/bytes_5</code> |
| `bytes_6` | <code>cat /inputs/bytes_6/bytes_6</code> | <code>page &lt; /inputs/bytes_6/bytes_6</code> | <code>html2markdown &lt; /inputs/bytes_6/bytes_6</code> |
| `bytes_7` | <code>cat /inputs/bytes_7/bytes_7</code> | <code>page &lt; /inputs/bytes_7/bytes_7</code> | <code>html2markdown &lt; /inputs/bytes_7/bytes_7</code> |
| `guice_1` | <code>cat /inputs/guice_1/guice_1</code> | <code>page &lt; /inputs/guice_1/guice_1</code> | <code>html2markdown &lt; /inputs/guice_1/guice_1</code> |
| `guice_2` | <code>cat /inputs/guice_2/guice_2</code> | <code>page &lt; /inputs/guice_2/guice_2</code> | <code>html2markdown &lt; /inputs/guice_2/guice_2</code> |
| `guice_3` | <code>cat /inputs/guice_3/guice_3</code> | <code>page &lt; /inputs/guice_3/guice_3</code> | <code>html2markdown &lt; /inputs/guice_3/guice_3</code> |
| `guice_4` | <code>cat /inputs/guice_4/guice_4</code> | <code>page &lt; /inputs/guice_4/guice_4</code> | <code>html2markdown &lt; /inputs/guice_4/guice_4</code> |
| `guice_5` | <code>cat /inputs/guice_5/guice_5</code> | <code>page &lt; /inputs/guice_5/guice_5</code> | <code>html2markdown &lt; /inputs/guice_5/guice_5</code> |
| `guice_6` | <code>cat /inputs/guice_6/guice_6</code> | <code>page &lt; /inputs/guice_6/guice_6</code> | <code>html2markdown &lt; /inputs/guice_6/guice_6</code> |
| `guice_7` | <code>cat /inputs/guice_7/guice_7</code> | <code>page &lt; /inputs/guice_7/guice_7</code> | <code>html2markdown &lt; /inputs/guice_7/guice_7</code> |
| `jest_1` | <code>cat /inputs/jest_1/jest_1</code> | <code>page &lt; /inputs/jest_1/jest_1</code> | <code>html2markdown &lt; /inputs/jest_1/jest_1</code> |
| `jest_2` | <code>cat /inputs/jest_2/jest_2</code> | <code>page &lt; /inputs/jest_2/jest_2</code> | <code>html2markdown &lt; /inputs/jest_2/jest_2</code> |
| `jest_3` | <code>cat /inputs/jest_3/jest_3</code> | <code>page &lt; /inputs/jest_3/jest_3</code> | <code>html2markdown &lt; /inputs/jest_3/jest_3</code> |
| `jest_4` | <code>cat /inputs/jest_4/jest_4</code> | <code>page &lt; /inputs/jest_4/jest_4</code> | <code>html2markdown &lt; /inputs/jest_4/jest_4</code> |
| `jest_5` | <code>cat /inputs/jest_5/jest_5</code> | <code>page &lt; /inputs/jest_5/jest_5</code> | <code>html2markdown &lt; /inputs/jest_5/jest_5</code> |
| `jest_6` | <code>cat /inputs/jest_6/jest_6</code> | <code>page &lt; /inputs/jest_6/jest_6</code> | <code>html2markdown &lt; /inputs/jest_6/jest_6</code> |
| `jest_7` | <code>cat /inputs/jest_7/jest_7</code> | <code>page &lt; /inputs/jest_7/jest_7</code> | <code>html2markdown &lt; /inputs/jest_7/jest_7</code> |
| `jekyll_1` | <code>cat /inputs/jekyll_1/jekyll_1</code> | <code>page &lt; /inputs/jekyll_1/jekyll_1</code> | <code>html2markdown &lt; /inputs/jekyll_1/jekyll_1</code> |
| `jekyll_2` | <code>cat /inputs/jekyll_2/jekyll_2</code> | <code>page &lt; /inputs/jekyll_2/jekyll_2</code> | <code>html2markdown &lt; /inputs/jekyll_2/jekyll_2</code> |
| `jekyll_3` | <code>cat /inputs/jekyll_3/jekyll_3</code> | <code>page &lt; /inputs/jekyll_3/jekyll_3</code> | <code>html2markdown &lt; /inputs/jekyll_3/jekyll_3</code> |
| `jekyll_4` | <code>cat /inputs/jekyll_4/jekyll_4</code> | <code>page &lt; /inputs/jekyll_4/jekyll_4</code> | <code>html2markdown &lt; /inputs/jekyll_4/jekyll_4</code> |
| `jekyll_5` | <code>cat /inputs/jekyll_5/jekyll_5</code> | <code>page &lt; /inputs/jekyll_5/jekyll_5</code> | <code>html2markdown &lt; /inputs/jekyll_5/jekyll_5</code> |
| `jekyll_6` | <code>cat /inputs/jekyll_6/jekyll_6</code> | <code>page &lt; /inputs/jekyll_6/jekyll_6</code> | <code>html2markdown &lt; /inputs/jekyll_6/jekyll_6</code> |
| `jekyll_7` | <code>cat /inputs/jekyll_7/jekyll_7</code> | <code>page &lt; /inputs/jekyll_7/jekyll_7</code> | <code>html2markdown &lt; /inputs/jekyll_7/jekyll_7</code> |
| `guidelines_1` | <code>cat /inputs/guidelines_1/guidelines_1</code> | <code>page &lt; /inputs/guidelines_1/guidelines_1</code> | <code>html2markdown &lt; /inputs/guidelines_1/guidelines_1</code> |
| `guidelines_2` | <code>cat /inputs/guidelines_2/guidelines_2</code> | <code>page &lt; /inputs/guidelines_2/guidelines_2</code> | <code>html2markdown &lt; /inputs/guidelines_2/guidelines_2</code> |
| `guidelines_3` | <code>cat /inputs/guidelines_3/guidelines_3</code> | <code>page &lt; /inputs/guidelines_3/guidelines_3</code> | <code>html2markdown &lt; /inputs/guidelines_3/guidelines_3</code> |
| `guidelines_4` | <code>cat /inputs/guidelines_4/guidelines_4</code> | <code>page &lt; /inputs/guidelines_4/guidelines_4</code> | <code>html2markdown &lt; /inputs/guidelines_4/guidelines_4</code> |
| `guidelines_5` | <code>cat /inputs/guidelines_5/guidelines_5</code> | <code>page &lt; /inputs/guidelines_5/guidelines_5</code> | <code>html2markdown &lt; /inputs/guidelines_5/guidelines_5</code> |
| `guidelines_6` | <code>cat /inputs/guidelines_6/guidelines_6</code> | <code>page &lt; /inputs/guidelines_6/guidelines_6</code> | <code>html2markdown &lt; /inputs/guidelines_6/guidelines_6</code> |
| `guidelines_7` | <code>cat /inputs/guidelines_7/guidelines_7</code> | <code>page &lt; /inputs/guidelines_7/guidelines_7</code> | <code>html2markdown &lt; /inputs/guidelines_7/guidelines_7</code> |
| `saved-admin-one` | <code>cat /inputs/admin_one_saved/admin_one_saved</code> | <code>page &lt; /inputs/admin_one_saved/admin_one_saved</code> | <code>html2markdown &lt; /inputs/admin_one_saved/admin_one_saved</code> |
| `saved-adminlte` | <code>cat /inputs/adminlte_saved/adminlte_saved</code> | <code>page &lt; /inputs/adminlte_saved/adminlte_saved</code> | <code>html2markdown &lt; /inputs/adminlte_saved/adminlte_saved</code> |
| `saved-arfa` | <code>cat /inputs/arfa_saved/arfa_saved</code> | <code>page &lt; /inputs/arfa_saved/arfa_saved</code> | <code>html2markdown &lt; /inputs/arfa_saved/arfa_saved</code> |
| `saved-atrana` | <code>cat /inputs/atrana_saved/atrana_saved</code> | <code>page &lt; /inputs/atrana_saved/atrana_saved</code> | <code>html2markdown &lt; /inputs/atrana_saved/atrana_saved</code> |
| `saved-azzara` | <code>cat /inputs/azzara_saved/azzara_saved</code> | <code>page &lt; /inputs/azzara_saved/azzara_saved</code> | <code>html2markdown &lt; /inputs/azzara_saved/azzara_saved</code> |
| `saved-bootflat` | <code>cat /inputs/bootflat_saved/bootflat_saved</code> | <code>page &lt; /inputs/bootflat_saved/bootflat_saved</code> | <code>html2markdown &lt; /inputs/bootflat_saved/bootflat_saved</code> |
| `saved-coreui` | <code>cat /inputs/coreui_saved/coreui_saved</code> | <code>page &lt; /inputs/coreui_saved/coreui_saved</code> | <code>html2markdown &lt; /inputs/coreui_saved/coreui_saved</code> |
| `saved-deskapp` | <code>cat /inputs/deskapp_saved/deskapp_saved</code> | <code>page &lt; /inputs/deskapp_saved/deskapp_saved</code> | <code>html2markdown &lt; /inputs/deskapp_saved/deskapp_saved</code> |
| `saved-label` | <code>cat /inputs/label_saved/label_saved</code> | <code>page &lt; /inputs/label_saved/label_saved</code> | <code>html2markdown &lt; /inputs/label_saved/label_saved</code> |
| `saved-sb-admin` | <code>cat /inputs/sb_admin_saved/sb_admin_saved</code> | <code>page &lt; /inputs/sb_admin_saved/sb_admin_saved</code> | <code>html2markdown &lt; /inputs/sb_admin_saved/sb_admin_saved</code> |
| `saved-shards` | <code>cat /inputs/shards_saved/shards_saved</code> | <code>page &lt; /inputs/shards_saved/shards_saved</code> | <code>html2markdown &lt; /inputs/shards_saved/shards_saved</code> |
| `saved-sleek` | <code>cat /inputs/sleek_saved/sleek_saved</code> | <code>page &lt; /inputs/sleek_saved/sleek_saved</code> | <code>html2markdown &lt; /inputs/sleek_saved/sleek_saved</code> |
| `saved-sneat` | <code>cat /inputs/sneat_saved/sneat_saved</code> | <code>page &lt; /inputs/sneat_saved/sneat_saved</code> | <code>html2markdown &lt; /inputs/sneat_saved/sneat_saved</code> |
| `saved-spur` | <code>cat /inputs/spur_saved/spur_saved</code> | <code>page &lt; /inputs/spur_saved/spur_saved</code> | <code>html2markdown &lt; /inputs/spur_saved/spur_saved</code> |
| `saved-startmin` | <code>cat /inputs/startmin_saved/startmin_saved</code> | <code>page &lt; /inputs/startmin_saved/startmin_saved</code> | <code>html2markdown &lt; /inputs/startmin_saved/startmin_saved</code> |
| `saved-voler` | <code>cat /inputs/voler_saved/voler_saved</code> | <code>page &lt; /inputs/voler_saved/voler_saved</code> | <code>html2markdown &lt; /inputs/voler_saved/voler_saved</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| page | https://github.com/versatile-sh/setsuzoku/releases/download/v0.3.0/setsuzoku-page-linux-x86_64 | `a29ab1f5580ce2c6be13247b76012a2caf82feac7ebd853d153e33caf08ba968` |
| h2m | https://github.com/JohannesKaufmann/html-to-markdown/releases/download/v2.5.3/html-to-markdown_Linux_x86_64.tar.gz | `a6e92fbbfc91d5288888a43c76da73f2d91ee447994892678174252406e11d65` |
| pydocs | https://www.python.org/ftp/python/doc/3.13.7/python-3.13.7-docs-html.tar.bz2 | `e9b69b505b9ae08da6b9192f6ce8fff171ba33f2b21b4f1c213369eac2f92cef` |
| httpx_1 | https://raw.githubusercontent.com/encode/httpx/16f349ef852635f79ded8e67f103dc5dba5e5ffa/advanced/authentication/index.html | `f3705c795cb7b0031406b72d6dc40b11a6ed2c142e389a0b6a5e99f04c02f090` |
| httpx_2 | https://raw.githubusercontent.com/encode/httpx/16f349ef852635f79ded8e67f103dc5dba5e5ffa/advanced/event-hooks/index.html | `c94eb1f73e9db28ba5274b4466de7855c200bc86b093109364eef9c159273ea3` |
| httpx_3 | https://raw.githubusercontent.com/encode/httpx/16f349ef852635f79ded8e67f103dc5dba5e5ffa/advanced/ssl/index.html | `64d5fa687dcfed09cab2d174fbd4fccd25420d9c3522b91870e32567910cfe3b` |
| httpx_4 | https://raw.githubusercontent.com/encode/httpx/16f349ef852635f79ded8e67f103dc5dba5e5ffa/advanced/transports/index.html | `25e38c08dd959daf62bf5e81b83941a64aa10e0bdc72dae0dd29b0d8d1b43da4` |
| httpx_5 | https://raw.githubusercontent.com/encode/httpx/16f349ef852635f79ded8e67f103dc5dba5e5ffa/compatibility/index.html | `9a08ed91483bfe435829e217035af1101d76ec9603a47b3c5d677e545e75f6d5` |
| httpx_6 | https://raw.githubusercontent.com/encode/httpx/16f349ef852635f79ded8e67f103dc5dba5e5ffa/exceptions/index.html | `b67458ed608fb362b505832374d258e55a3da16bb32b27634bf7460fd4009150` |
| httpx_7 | https://raw.githubusercontent.com/encode/httpx/16f349ef852635f79ded8e67f103dc5dba5e5ffa/quickstart/index.html | `dcd700e8da298ec19a0d75f1ef097c92d61c57c614fe7e2f1c827d12547c1565` |
| bytes_1 | https://raw.githubusercontent.com/tokio-rs/bytes/0b9e16d0371b9fa1abfe25ea602bcf34025f5da2/bytes/all.html | `b79ce5fbf4c8c186c8cc9ed32d2da2186d0cc57c843afb554cb26c7b213cccf9` |
| bytes_2 | https://raw.githubusercontent.com/tokio-rs/bytes/0b9e16d0371b9fa1abfe25ea602bcf34025f5da2/bytes/buf/index.html | `3f6ee5ce0263cdf33eeaab2530b8315653f8d9b71a40295d6a9b1f5314c44fee` |
| bytes_3 | https://raw.githubusercontent.com/tokio-rs/bytes/0b9e16d0371b9fa1abfe25ea602bcf34025f5da2/bytes/buf/struct.Limit.html | `6918f8e471c4f7346c5cfc29e4c64f42b58c5fe91a31eddb23fa8a0ba2eb761b` |
| bytes_4 | https://raw.githubusercontent.com/tokio-rs/bytes/0b9e16d0371b9fa1abfe25ea602bcf34025f5da2/bytes/buf/struct.Reader.html | `803f0977e172f221664892bdbb4eeabb89aeb975955720da3618419cd7d8ff69` |
| bytes_5 | https://raw.githubusercontent.com/tokio-rs/bytes/0b9e16d0371b9fa1abfe25ea602bcf34025f5da2/bytes/buf/struct.UninitSlice.html | `61a0bc7c317667809d2badcde26b23bb09c31a989ac371df2b8b3e319fcb3830` |
| bytes_6 | https://raw.githubusercontent.com/tokio-rs/bytes/0b9e16d0371b9fa1abfe25ea602bcf34025f5da2/bytes/buf/struct.Writer.html | `95cbe1291caab8ad1fd3740d9d3f36b86dfe8e5d0b50281d37ad9d4b7ab67557` |
| bytes_7 | https://raw.githubusercontent.com/tokio-rs/bytes/0b9e16d0371b9fa1abfe25ea602bcf34025f5da2/bytes/index.html | `31e80864a542e09aef3be3bbdd9f05c03cb0b1353ca68850e5973a86237b1605` |
| guice_1 | https://raw.githubusercontent.com/google/guice/591cb6024ccb1770bc98927918bd876742dc8123/api-docs/7.0.0-rc1/javadoc/allclasses-index.html | `4bdd750d4b45860100206660ec4ae1f5c378f8f47195a70f8b88cfcde3748fbe` |
| guice_2 | https://raw.githubusercontent.com/google/guice/591cb6024ccb1770bc98927918bd876742dc8123/api-docs/7.0.0-rc1/javadoc/com/google/inject/class-use/AbstractModule.html | `4cd53d28682d46465a1730bc5b1e422ed3e8bd9379c7f0692b6075bb68a6ae1e` |
| guice_3 | https://raw.githubusercontent.com/google/guice/591cb6024ccb1770bc98927918bd876742dc8123/api-docs/7.0.0-rc1/javadoc/com/google/inject/grapher/class-use/EdgeCreator.html | `008074fcc739f943be1b7aa6641e068ff4b70095e3ff570a14c1c6e362c86afd` |
| guice_4 | https://raw.githubusercontent.com/google/guice/591cb6024ccb1770bc98927918bd876742dc8123/api-docs/7.0.0-rc1/javadoc/com/google/inject/multibindings/StringMapKey.html | `c0726897eb2798713077b936869c6e6e09353516caedc9394d77575947d60e9e` |
| guice_5 | https://raw.githubusercontent.com/google/guice/591cb6024ccb1770bc98927918bd876742dc8123/api-docs/7.0.0-rc1/javadoc/com/google/inject/servlet/RequestParameters.html | `d0da1235454ef6ed14e8fe275014cfbb153570f97b8419e60f950f606eff1759` |
| guice_6 | https://raw.githubusercontent.com/google/guice/591cb6024ccb1770bc98927918bd876742dc8123/api-docs/7.0.0-rc1/javadoc/com/google/inject/spi/ProviderWithDependencies.html | `aaed65161edf1eaf7502980bf0e9cfa2eecece55f1d6370ab51181706abfc63a` |
| guice_7 | https://raw.githubusercontent.com/google/guice/591cb6024ccb1770bc98927918bd876742dc8123/api-docs/7.0.0-rc1/javadoc/com/google/inject/spi/class-use/TypeListenerBinding.html | `f329baf9a82802001068ddd21048ccd8adae7f50a254cf4d87db5eb9bad38bd4` |
| jest_1 | https://raw.githubusercontent.com/facebook/jest/a2734ec7dd357b6e9e2fd7fe5957184d3032ed23/docs/en/22.x/api.html | `ac6b1ad37613e4688382e8e321ac98a5192c219f0059b85129e41a7304934288` |
| jest_2 | https://raw.githubusercontent.com/facebook/jest/a2734ec7dd357b6e9e2fd7fe5957184d3032ed23/docs/en/26.0/jest-object.html | `3f0023024740f0a699df9aa3b47993da41509dea1f96da5c9006bcc9550a5a98` |
| jest_3 | https://raw.githubusercontent.com/facebook/jest/a2734ec7dd357b6e9e2fd7fe5957184d3032ed23/docs/es-ES/26.5/environment-variables.html | `9ef454e188e0142b327fed297eddccf2b85d94d5563325906b4edfb2a114b354` |
| jest_4 | https://raw.githubusercontent.com/facebook/jest/a2734ec7dd357b6e9e2fd7fe5957184d3032ed23/docs/pt-BR/22.x/api.html | `7ea419e5bf0c112dde74f3fa7c3b5849f448dfd11f41a80b20abb14bf2c1afc3` |
| jest_5 | https://raw.githubusercontent.com/facebook/jest/a2734ec7dd357b6e9e2fd7fe5957184d3032ed23/docs/ro/23.x/puppeteer/index.html | `9552842bdf54b0aeca29a4bcb2c29d80931666057d533da0974d9f6f78183ec9` |
| jest_6 | https://raw.githubusercontent.com/facebook/jest/a2734ec7dd357b6e9e2fd7fe5957184d3032ed23/docs/ru/26.0/more-resources/index.html | `c4f20aa33ba83af5776f211007ec5fb292050fad0135bf83c49687aaada8b8ed` |
| jest_7 | https://raw.githubusercontent.com/facebook/jest/a2734ec7dd357b6e9e2fd7fe5957184d3032ed23/docs/uk/26.5/ecmascript-modules/index.html | `b95c2a67b4b54da972095d7f76e194224a5bc937620e23d9bfc142d398c34e4c` |
| jekyll_1 | https://raw.githubusercontent.com/jekyll/jekyll/5292d786a962a18daa0ed07dc9b35292e5064ce9/docs/assets/index.html | `47b7da0d6f506d270ecc609a457804d988d4fa5431c1420662a05660746fbe52` |
| jekyll_2 | https://raw.githubusercontent.com/jekyll/jekyll/5292d786a962a18daa0ed07dc9b35292e5064ce9/docs/configuration/options/index.html | `bec5e4dc22bc86626ff75c63a5774658d62ed34f8f5392a795e7567ad16572a3` |
| jekyll_3 | https://raw.githubusercontent.com/jekyll/jekyll/5292d786a962a18daa0ed07dc9b35292e5064ce9/docs/deployment/third-party/index.html | `17ed24bbc6343f0744169d59f7152b388d44e6dc2e0d748a71da22e1df58580e` |
| jekyll_4 | https://raw.githubusercontent.com/jekyll/jekyll/5292d786a962a18daa0ed07dc9b35292e5064ce9/docs/liquid/index.html | `2b9488f3e4902a56d2b58e6a0a1c10fc61c1dcd41f8b068e0c9fd53cc5f51fc6` |
| jekyll_5 | https://raw.githubusercontent.com/jekyll/jekyll/5292d786a962a18daa0ed07dc9b35292e5064ce9/docs/markdown-101/index.html | `dc822a699b2d427ada82f2c8b8949bc2ee291cff9c0045b57b705352991be6c2` |
| jekyll_6 | https://raw.githubusercontent.com/jekyll/jekyll/5292d786a962a18daa0ed07dc9b35292e5064ce9/docs/plugins/your-first-plugin/index.html | `142ec4f4d652ebd8bf2aa48258fd3c413f03e54a9c3b6957964eb32094eb693d` |
| jekyll_7 | https://raw.githubusercontent.com/jekyll/jekyll/5292d786a962a18daa0ed07dc9b35292e5064ce9/docs/step-by-step/08-blogging/index.html | `efe6fe514f54ee973efc24f738e74018e070cd440a7e29c5a3d8f569e4da2b2e` |
| guidelines_1 | https://raw.githubusercontent.com/rust-lang/api-guidelines/1d32ac04419d94a8f9f7f30dab0e3ca78959ad94/about.html | `5f505703d67edbc1e679077a5ee44b139025dc6bc417994905900f2bb0e5afc8` |
| guidelines_2 | https://raw.githubusercontent.com/rust-lang/api-guidelines/1d32ac04419d94a8f9f7f30dab0e3ca78959ad94/checklist.html | `68aecc050fcda720455a53b820bf623f27392faeacdd00928d396ab5967776fa` |
| guidelines_3 | https://raw.githubusercontent.com/rust-lang/api-guidelines/1d32ac04419d94a8f9f7f30dab0e3ca78959ad94/dependability.html | `6355109ced1233f6d335119f7ce067301b0c68087f81e66cc6790aa92c4800f5` |
| guidelines_4 | https://raw.githubusercontent.com/rust-lang/api-guidelines/1d32ac04419d94a8f9f7f30dab0e3ca78959ad94/external-links.html | `593062d110c8e4203a93cb4ab583bec356ce9bcc68d74905ad26291ecf01d0f8` |
| guidelines_5 | https://raw.githubusercontent.com/rust-lang/api-guidelines/1d32ac04419d94a8f9f7f30dab0e3ca78959ad94/index.html | `232058b56bdaf145f663f9a5f0255effca43b8886383ea8342b5c3fadfdeba3d` |
| guidelines_6 | https://raw.githubusercontent.com/rust-lang/api-guidelines/1d32ac04419d94a8f9f7f30dab0e3ca78959ad94/macros.html | `193a85422491994c3959ace388c9046febe7277f1651e1d964c83a41982e558b` |
| guidelines_7 | https://raw.githubusercontent.com/rust-lang/api-guidelines/1d32ac04419d94a8f9f7f30dab0e3ca78959ad94/necessities.html | `1e0a791145f72b6e7ff496ca429fc9aa6e87367f7050e83cbbc3d26c814649ca` |
| admin_one_saved | https://raw.githubusercontent.com/justboil/admin-one-tailwind/5a033707365a7b4f290d9dfdd5d7f09ad4dd6129/dist/profile.html | `6ba8abcc19d37bdc84d2d6850a96122a1f1539d308c5a33da7ba4bd5e9593a81` |
| adminlte_saved | https://raw.githubusercontent.com/ColorlibHQ/AdminLTE/cabde18acd15d59073b46dfa03e4dd643d4b4d85/dist/pages/profile.html | `151792d569d97179f107323b27b36befb5b7d9e3943c1fbc9fdac9881408e461` |
| arfa_saved | https://raw.githubusercontent.com/abdulisabdul/arfa/de55953adecdfc365e6bf136a23df40ea8e3b6f9/dist/pages/form-datepicker.html | `f267231af976c6f8dcac22f6eae694a9567a274a58aedffa75218ebd27710147` |
| atrana_saved | https://raw.githubusercontent.com/atranathemes/Atrana/05641caf6149d5cc186449b32e42370a0cd0ad5c/my-profile.html | `adee2d7bc4f118f7826af86f8b485828368efd534af3a8e91b0b4fe4fdbde438` |
| azzara_saved | https://raw.githubusercontent.com/themekita/azzara-admin-dashboard-template/54610dc5a45e05eb1e5d07415fcb72da4566a1cf/examples/forms/forms.html | `714c804bdc5a2f39fdb96a5947cb00e12db389aa5ebe3c6c3e2b88c9c02d730c` |
| bootflat_saved | https://raw.githubusercontent.com/silverbux/bootflat-admin/0975956eac2c3657a6e4d21923ce911631bfcd40/forms.html | `3349caef43e957b9eb328377c390ce1e27ff672d28bf6fc68bc680e3526ee586` |
| coreui_saved | https://raw.githubusercontent.com/coreui/coreui-free-bootstrap-admin-template/2896b74f6ce9546c506ae168847b807a17783f73/src/views/forms/form-control.html | `83f1378f756bc41190f11a152cbcb2bf3f01586bcaa3e2fcaa4fd8a2627c2bd2` |
| deskapp_saved | https://raw.githubusercontent.com/dropways/deskapp/a4d9f84d11ce280a5a21f244764aef9ce6dd185f/html5-editor.html | `76ef3d7decf60a0d8e18a350b7566129b0831008cd58a1ba85819ef53cd8aa2a` |
| label_saved | https://raw.githubusercontent.com/uxcandy/Label-Free-Bootstrap-Admin-Template/ea50ff5649caeeb72c4d445f8dbefd29fbd55c42/src/demo_1/pages/forms/form-elements.html | `48ceea5aad27bd43455a97c7c0013f3dbf60eed93bebfcabb9e6dae3a0020842` |
| sb_admin_saved | https://raw.githubusercontent.com/lmaccherone/sb-admin-2-meteor/6b13ae5843a895d9d7e2b7f6830a50ce08ccf160/private/html.original/forms.html | `5e39e6ad254377567286dc1ec15e27bd13a0c751f6bee302613ce63c69caacf4` |
| shards_saved | https://raw.githubusercontent.com/DesignRevision/shards-dashboard/525efdca736a2203b8c3e5f8f64c766841e71c57/form-components.html | `a1dd0362d96fca20d35ceb08682aa4a169003273c3a54bed1f10b5f42fb3c63e` |
| sleek_saved | https://raw.githubusercontent.com/themefisher/sleek-bootstrap/ac1cc2dcd5d279e840d8ccd362407e06651852e9/theme/basic-input.html | `f3bcb99c9d2265794090a6c8f3162d62499090c43429989015740bd8de5d8e31` |
| sneat_saved | https://raw.githubusercontent.com/themeselection/sneat-bootstrap-html-admin-template-free/de094c2bf89e602054b7c14f46c9a3a5b9f6cac9/html/form-layouts-vertical.html | `32cdc58cb8fd564c748a4634dfb651191ed45f192fdd144d7ce800af7bba3b33` |
| spur_saved | https://raw.githubusercontent.com/HackerThemes/spur-template/7ea0c1586828b65afd53f88703d93c9c352e60bb/dist/html/forms.html | `32ea79cb581f3669b7da0132b4daedebc710dcc68609da380be18d3fbc0e212a` |
| startmin_saved | https://raw.githubusercontent.com/secondtruth/startmin/d1778e71353eb815f66515e8324d950b97a2b0ab/pages/forms.html | `25df4502aa9ab373401bd1cc5f7d8e82b246d39d06a8d5fcda11e92400fd249b` |
| voler_saved | https://raw.githubusercontent.com/zuramai/voler/7318fb9b17f51a180f97960ff69e0e18d002d00d/dist/form-element-input-group.html | `f2a730302e4d7d7c59153a99275783af6ed35d34c85fb285d45f3c27b8bbabaa` |
