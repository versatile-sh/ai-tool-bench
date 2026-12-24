# html-to-markdown 2.5.3 on documentation pages

**The idea.** Turn a page into text before an agent reads it, and compare with stripping the tags by one line of Perl.

**Question.** When an agent reads a web page, how much smaller is it as Markdown than as HTML, and than the HTML with the tags stripped by one line of Perl?

## How this test is built

|  |  |
|---|---|
| **Test** | Web page reading |
| **Jobs** | 63 documentation pages from seven sites made by seven generators |
| **Runs** | 3 per item and side; one different byte stops the case |
| **Agent** | none: the tool runs directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Those facts still visible. Code examples and tables are not checked. |
| **Who judges** | a program: it looks for titles, external links, the first words of each paragraph and, for Python, the documented names |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Seven sites built by seven different generators, one family each, so the result speaks for documentation sites and not for one of them. Python 3.13.7 library documentation (Sphinx): every fifth page, by name, between 1,500 and 30,000 characters of HTML, chosen first. The other six were added after that run, by a rule written before any of their results: the gh-pages branch of httpx (MkDocs Material, BSD-3-Clause), bytes (rustdoc, MIT), Guice (Javadoc of the newest release folder, Apache-2.0), Jest (Docusaurus, MIT), Jekyll (Jekyll, MIT) and the Rust API Guidelines (mdBook, MIT or Apache-2.0) at a fixed commit; of the pages that name their generator, are not a redirect or a 404 page and have 1,500 to 100,000 characters, seven evenly spaced by path. A Doxygen site (cereal) had no page that met the rule. These are documentation pages; a commercial page with scripts and adverts may behave differently. Checked: titles, the first plain words of each paragraph, external links and, for Python, the documented names; code examples and tables are not. A text is compared up to its first HTML entity, backtick or parenthesis, because the converter writes those in another way without losing them. The converter is run with its defaults and keeps the navigation of the page. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 1,705 of 1,705 (100.0%) | 495,775 | the reference | 493,380 | the reference | 1,700,471 | the reference |
| strip-tags | information still visible: 1,097 of 1,705 (64.3%) | 74,363 | -86.2% (-87.5% to -82.6%) | 74,515 | -86.0% (-87.3% to -82.4%) | 319,485 | -83.0% (-84.6% to -73.3%) |
| html2markdown | information still visible: 1,685 of 1,705 (98.8%) | 140,176 | -74.6% (-80.9% to -68.1%) | 140,483 | -74.5% (-80.7% to -67.9%) | 530,503 | -72.8% (-78.1% to -64.9%) |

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

### html2markdown vs raw

**Thesis.** Markdown is much smaller than the HTML and keeps the object names and the external links.

**Verdict: shorter page in most examples, but information is missing.**

**Quality first**

- information still visible: 1,685 of 1,705 (98.8%), against 1,705 of 1,705 (100.0%); difference -1.2 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -74.6%; 95% interval: -80.9% to -68.1%
- better in 7 items, worse in 0, equal in 0; a fair coin would split 7 items at least this unevenly with probability 0.0156
- same exit code as the original in 63 of 63
- tokens_cl100k: -74.5% (-80.7% to -67.9%), shorter page
- bytes: -72.8% (-78.1% to -64.9%), shorter page

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 7 of 7 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0156 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0469

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -68.1%).

**What this test could have seen on tokens:** a real change of -43.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### html2markdown vs strip-tags

**Thesis.** The converter gives a smaller text than one line of Perl that strips the tags.

**Verdict: longer page in most examples and information is missing.**

**Quality first**

- information still visible: 1,685 of 1,705 (98.8%), against 1,097 of 1,705 (64.3%); difference +34.5 points, everything counted: worse

**Evidence for the thesis**

- same exit code as the original in 63 of 63

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- tokens: typically +84.1%; 95% interval: +43.8% to +145.9%
- better in 0 items, worse in 7, equal in 0; a fair coin would split 7 items at least this unevenly with probability 0.0156
- tokens_cl100k: +82.3% (+42.9% to +142.4%), longer page
- bytes: +59.9% (+26.0% to +117.7%), longer page

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 7 of 7 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0156 over every combination, which agrees
- count tokens with a second counter: worsens
- ask all 3 questions of this test at once: the coin test becomes 0.0469

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at +43.8%).

**What this test could have seen on tokens:** a real change of -40.6% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

### strip-tags vs raw

**Thesis.** Stripping the tags makes the page much smaller and loses every link address.

**Verdict: shorter page in most examples, but information is missing.**

**Quality first**

- information still visible: 1,097 of 1,705 (64.3%), against 1,705 of 1,705 (100.0%); difference -35.7 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -86.2%; 95% interval: -87.5% to -82.6%
- better in 7 items, worse in 0, equal in 0; a fair coin would split 7 items at least this unevenly with probability 0.0156
- same exit code as the original in 63 of 63
- tokens_cl100k: -86.0% (-87.3% to -82.4%), shorter page
- bytes: -83.0% (-84.6% to -73.3%), shorter page

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 7 of 7 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0156 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 3 questions of this test at once: the coin test becomes 0.0469

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -82.6%).

**What this test could have seen on tokens:** a real change of -27.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| html2markdown vs raw | information still visible | 1,705 of 1,705 (100.0%) | 1,685 of 1,705 (98.8%) | -1.2 points, everything counted | 0 / 20 / 1,685 | everything counted | **worse** |
| html2markdown vs strip-tags | information still visible | 1,097 of 1,705 (64.3%) | 1,685 of 1,705 (98.8%) | +34.5 points, everything counted | 596 / 8 / 1,101 | everything counted | **worse** |
| strip-tags vs raw | information still visible | 1,705 of 1,705 (100.0%) | 1,097 of 1,705 (64.3%) | -35.7 points, everything counted | 0 / 608 / 1,097 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| html2markdown vs raw | tokens | 495,775 | 140,176 | -71.7% | -74.5% | -74.6% | -80.9% to -68.1% | 7 / 0 / 0 | 0.0156 | 0 | shorter page |
| html2markdown vs raw | tokens_cl100k | 493,380 | 140,483 | -71.5% | -74.4% | -74.5% | -80.7% to -67.9% | 7 / 0 / 0 | 0.0156 | 0 | shorter page |
| html2markdown vs raw | bytes | 1,700,471 | 530,503 | -68.8% | -72.7% | -72.8% | -78.1% to -64.9% | 7 / 0 / 0 | 0.0156 | 0 | shorter page |
| html2markdown vs strip-tags | tokens | 74,363 | 140,176 | +88.5% | +83.0% | +84.1% | +43.8% to +145.9% | 0 / 7 / 0 | 0.0156 | 0 | longer page |
| html2markdown vs strip-tags | tokens_cl100k | 74,515 | 140,483 | +88.5% | +83.7% | +82.3% | +42.9% to +142.4% | 0 / 7 / 0 | 0.0156 | 0 | longer page |
| html2markdown vs strip-tags | bytes | 319,485 | 530,503 | +66.0% | +61.0% | +59.9% | +26.0% to +117.7% | 0 / 7 / 0 | 0.0156 | 0 | longer page |
| strip-tags vs raw | tokens | 495,775 | 74,363 | -85.0% | -86.8% | -86.2% | -87.5% to -82.6% | 7 / 0 / 0 | 0.0156 | 0 | shorter page |
| strip-tags vs raw | tokens_cl100k | 493,380 | 74,515 | -84.9% | -86.5% | -86.0% | -87.3% to -82.4% | 7 / 0 / 0 | 0.0156 | 0 | shorter page |
| strip-tags vs raw | bytes | 1,700,471 | 319,485 | -81.2% | -83.9% | -83.0% | -84.6% to -73.3% | 7 / 0 / 0 | 0.0156 | 0 | shorter page |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | strip-tags | html2markdown | raw: facts | strip-tags: facts | html2markdown: facts |
|---|---|---|---|---|---|---|
| `aifc` | [3,979](evidence/html-to-markdown/aifc.raw.txt) | [479](evidence/html-to-markdown/aifc.strip-tags.txt) | [789](evidence/html-to-markdown/aifc.html2markdown.txt) | 4 of 4 | 2 of 4 | 4 of 4 |
| `asyncio-platforms` | [6,717](evidence/html-to-markdown/asyncio-platforms.raw.txt) | [926](evidence/html-to-markdown/asyncio-platforms.strip-tags.txt) | [2,001](evidence/html-to-markdown/asyncio-platforms.html2markdown.txt) | 12 of 12 | 8 of 12 | 12 of 12 |
| `binary` | [5,234](evidence/html-to-markdown/binary.raw.txt) | [639](evidence/html-to-markdown/binary.strip-tags.txt) | [1,358](evidence/html-to-markdown/binary.html2markdown.txt) | 4 of 4 | 4 of 4 | 4 of 4 |
| `cmdline` | [6,172](evidence/html-to-markdown/cmdline.raw.txt) | [526](evidence/html-to-markdown/cmdline.strip-tags.txt) | [1,544](evidence/html-to-markdown/cmdline.html2markdown.txt) | 3 of 3 | 3 of 3 | 3 of 3 |
| `concurrent` | [3,825](evidence/html-to-markdown/concurrent.raw.txt) | [389](evidence/html-to-markdown/concurrent.strip-tags.txt) | [730](evidence/html-to-markdown/concurrent.html2markdown.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `crypto` | [4,693](evidence/html-to-markdown/crypto.raw.txt) | [504](evidence/html-to-markdown/crypto.strip-tags.txt) | [1,077](evidence/html-to-markdown/crypto.html2markdown.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `distutils` | [4,039](evidence/html-to-markdown/distutils.raw.txt) | [467](evidence/html-to-markdown/distutils.strip-tags.txt) | [807](evidence/html-to-markdown/distutils.html2markdown.txt) | 5 of 5 | 2 of 5 | 5 of 5 |
| `filesys` | [5,776](evidence/html-to-markdown/filesys.raw.txt) | [688](evidence/html-to-markdown/filesys.strip-tags.txt) | [1,465](evidence/html-to-markdown/filesys.html2markdown.txt) | 5 of 5 | 3 of 5 | 4 of 5 |
| `grp` | [5,193](evidence/html-to-markdown/grp.raw.txt) | [726](evidence/html-to-markdown/grp.strip-tags.txt) | [1,119](evidence/html-to-markdown/grp.html2markdown.txt) | 26 of 26 | 25 of 26 | 22 of 26 |
| `imghdr` | [4,124](evidence/html-to-markdown/imghdr.raw.txt) | [500](evidence/html-to-markdown/imghdr.strip-tags.txt) | [854](evidence/html-to-markdown/imghdr.html2markdown.txt) | 8 of 8 | 3 of 8 | 8 of 8 |
| `language` | [5,577](evidence/html-to-markdown/language.raw.txt) | [612](evidence/html-to-markdown/language.strip-tags.txt) | [1,355](evidence/html-to-markdown/language.html2markdown.txt) | 3 of 3 | 3 of 3 | 3 of 3 |
| `modulefinder` | [7,687](evidence/html-to-markdown/modulefinder.raw.txt) | [1,090](evidence/html-to-markdown/modulefinder.strip-tags.txt) | [1,581](evidence/html-to-markdown/modulefinder.html2markdown.txt) | 17 of 17 | 16 of 17 | 17 of 17 |
| `nis` | [4,027](evidence/html-to-markdown/nis.raw.txt) | [475](evidence/html-to-markdown/nis.strip-tags.txt) | [798](evidence/html-to-markdown/nis.html2markdown.txt) | 4 of 4 | 2 of 4 | 4 of 4 |
| `pickletools` | [7,140](evidence/html-to-markdown/pickletools.raw.txt) | [1,179](evidence/html-to-markdown/pickletools.strip-tags.txt) | [1,795](evidence/html-to-markdown/pickletools.html2markdown.txt) | 25 of 25 | 24 of 25 | 25 of 25 |
| `pyclbr` | [7,558](evidence/html-to-markdown/pyclbr.raw.txt) | [1,221](evidence/html-to-markdown/pyclbr.strip-tags.txt) | [1,934](evidence/html-to-markdown/pyclbr.html2markdown.txt) | 32 of 32 | 31 of 32 | 32 of 32 |
| `security_warnings` | [5,302](evidence/html-to-markdown/security_warnings.raw.txt) | [604](evidence/html-to-markdown/security_warnings.strip-tags.txt) | [1,371](evidence/html-to-markdown/security_warnings.html2markdown.txt) | 4 of 4 | 3 of 4 | 4 of 4 |
| `sunau` | [4,008](evidence/html-to-markdown/sunau.raw.txt) | [460](evidence/html-to-markdown/sunau.strip-tags.txt) | [783](evidence/html-to-markdown/sunau.html2markdown.txt) | 4 of 4 | 2 of 4 | 4 of 4 |
| `termios` | [8,448](evidence/html-to-markdown/termios.raw.txt) | [1,327](evidence/html-to-markdown/termios.strip-tags.txt) | [1,954](evidence/html-to-markdown/termios.html2markdown.txt) | 29 of 29 | 27 of 29 | 28 of 29 |
| `tkinter-font` | [7,057](evidence/html-to-markdown/tkinter-font.raw.txt) | [920](evidence/html-to-markdown/tkinter-font.strip-tags.txt) | [1,587](evidence/html-to-markdown/tkinter-font.html2markdown.txt) | 30 of 30 | 27 of 30 | 30 of 30 |
| `urllib-error` | [6,146](evidence/html-to-markdown/urllib-error.raw.txt) | [781](evidence/html-to-markdown/urllib-error.strip-tags.txt) | [1,429](evidence/html-to-markdown/urllib-error.html2markdown.txt) | 23 of 23 | 21 of 23 | 22 of 23 |
| `winsound` | [8,306](evidence/html-to-markdown/winsound.raw.txt) | [1,268](evidence/html-to-markdown/winsound.strip-tags.txt) | [2,049](evidence/html-to-markdown/winsound.html2markdown.txt) | 38 of 38 | 38 of 38 | 37 of 38 |
| `httpx_1` | [16,248](evidence/html-to-markdown/httpx_1.raw.txt) | [2,145](evidence/html-to-markdown/httpx_1.strip-tags.txt) | [2,331](evidence/html-to-markdown/httpx_1.html2markdown.txt) | 28 of 28 | 23 of 28 | 28 of 28 |
| `httpx_2` | [9,482](evidence/html-to-markdown/httpx_2.raw.txt) | [715](evidence/html-to-markdown/httpx_2.strip-tags.txt) | [897](evidence/html-to-markdown/httpx_2.html2markdown.txt) | 16 of 16 | 13 of 16 | 16 of 16 |
| `httpx_3` | [10,619](evidence/html-to-markdown/httpx_3.raw.txt) | [943](evidence/html-to-markdown/httpx_3.strip-tags.txt) | [1,404](evidence/html-to-markdown/httpx_3.html2markdown.txt) | 23 of 23 | 14 of 23 | 23 of 23 |
| `httpx_4` | [23,883](evidence/html-to-markdown/httpx_4.raw.txt) | [3,815](evidence/html-to-markdown/httpx_4.strip-tags.txt) | [4,113](evidence/html-to-markdown/httpx_4.html2markdown.txt) | 63 of 63 | 55 of 63 | 63 of 63 |
| `httpx_5` | [15,084](evidence/html-to-markdown/httpx_5.raw.txt) | [2,251](evidence/html-to-markdown/httpx_5.strip-tags.txt) | [3,126](evidence/html-to-markdown/httpx_5.html2markdown.txt) | 68 of 68 | 56 of 68 | 68 of 68 |
| `httpx_6` | [12,519](evidence/html-to-markdown/httpx_6.raw.txt) | [1,065](evidence/html-to-markdown/httpx_6.strip-tags.txt) | [1,582](evidence/html-to-markdown/httpx_6.html2markdown.txt) | 44 of 44 | 41 of 44 | 44 of 44 |
| `httpx_7` | [25,251](evidence/html-to-markdown/httpx_7.raw.txt) | [4,987](evidence/html-to-markdown/httpx_7.strip-tags.txt) | [4,435](evidence/html-to-markdown/httpx_7.html2markdown.txt) | 65 of 65 | 61 of 65 | 65 of 65 |
| `bytes_1` | [1,061](evidence/html-to-markdown/bytes_1.raw.txt) | [82](evidence/html-to-markdown/bytes_1.strip-tags.txt) | [226](evidence/html-to-markdown/bytes_1.html2markdown.txt) | 1 of 1 | 1 of 1 | 1 of 1 |
| `bytes_2` | [1,799](evidence/html-to-markdown/bytes_2.raw.txt) | [276](evidence/html-to-markdown/bytes_2.strip-tags.txt) | [564](evidence/html-to-markdown/bytes_2.html2markdown.txt) | 5 of 5 | 4 of 5 | 5 of 5 |
| `bytes_3` | [19,054](evidence/html-to-markdown/bytes_3.raw.txt) | [2,950](evidence/html-to-markdown/bytes_3.strip-tags.txt) | [9,874](evidence/html-to-markdown/bytes_3.html2markdown.txt) | 76 of 76 | 6 of 76 | 76 of 76 |
| `bytes_4` | [19,522](evidence/html-to-markdown/bytes_4.raw.txt) | [2,451](evidence/html-to-markdown/bytes_4.strip-tags.txt) | [9,551](evidence/html-to-markdown/bytes_4.html2markdown.txt) | 124 of 124 | 5 of 124 | 124 of 124 |
| `bytes_5` | [18,356](evidence/html-to-markdown/bytes_5.raw.txt) | [2,677](evidence/html-to-markdown/bytes_5.strip-tags.txt) | [9,765](evidence/html-to-markdown/bytes_5.html2markdown.txt) | 62 of 62 | 12 of 62 | 62 of 62 |
| `bytes_6` | [11,706](evidence/html-to-markdown/bytes_6.raw.txt) | [1,586](evidence/html-to-markdown/bytes_6.strip-tags.txt) | [5,943](evidence/html-to-markdown/bytes_6.html2markdown.txt) | 83 of 83 | 5 of 83 | 83 of 83 |
| `bytes_7` | [2,657](evidence/html-to-markdown/bytes_7.raw.txt) | [664](evidence/html-to-markdown/bytes_7.strip-tags.txt) | [1,062](evidence/html-to-markdown/bytes_7.html2markdown.txt) | 12 of 12 | 8 of 12 | 12 of 12 |
| `guice_1` | [24,373](evidence/html-to-markdown/guice_1.raw.txt) | [3,711](evidence/html-to-markdown/guice_1.strip-tags.txt) | [11,902](evidence/html-to-markdown/guice_1.html2markdown.txt) | 6 of 6 | 1 of 6 | 6 of 6 |
| `guice_2` | [3,474](evidence/html-to-markdown/guice_2.raw.txt) | [517](evidence/html-to-markdown/guice_2.strip-tags.txt) | [1,008](evidence/html-to-markdown/guice_2.html2markdown.txt) | 2 of 2 | 1 of 2 | 2 of 2 |
| `guice_3` | [2,220](evidence/html-to-markdown/guice_3.raw.txt) | [270](evidence/html-to-markdown/guice_3.strip-tags.txt) | [498](evidence/html-to-markdown/guice_3.html2markdown.txt) | 2 of 2 | 1 of 2 | 2 of 2 |
| `guice_4` | [2,489](evidence/html-to-markdown/guice_4.raw.txt) | [280](evidence/html-to-markdown/guice_4.strip-tags.txt) | [512](evidence/html-to-markdown/guice_4.html2markdown.txt) | 10 of 10 | 3 of 10 | 4 of 10 |
| `guice_5` | [1,962](evidence/html-to-markdown/guice_5.raw.txt) | [247](evidence/html-to-markdown/guice_5.strip-tags.txt) | [389](evidence/html-to-markdown/guice_5.html2markdown.txt) | 9 of 9 | 2 of 9 | 3 of 9 |
| `guice_6` | [2,186](evidence/html-to-markdown/guice_6.raw.txt) | [340](evidence/html-to-markdown/guice_6.strip-tags.txt) | [558](evidence/html-to-markdown/guice_6.html2markdown.txt) | 3 of 3 | 2 of 3 | 3 of 3 |
| `guice_7` | [2,086](evidence/html-to-markdown/guice_7.raw.txt) | [236](evidence/html-to-markdown/guice_7.strip-tags.txt) | [441](evidence/html-to-markdown/guice_7.html2markdown.txt) | 2 of 2 | 1 of 2 | 2 of 2 |
| `jest_1` | [13,442](evidence/html-to-markdown/jest_1.raw.txt) | [2,825](evidence/html-to-markdown/jest_1.strip-tags.txt) | [4,059](evidence/html-to-markdown/jest_1.html2markdown.txt) | 53 of 53 | 46 of 53 | 53 of 53 |
| `jest_2` | [32,972](evidence/html-to-markdown/jest_2.raw.txt) | [5,190](evidence/html-to-markdown/jest_2.strip-tags.txt) | [7,501](evidence/html-to-markdown/jest_2.html2markdown.txt) | 137 of 137 | 127 of 137 | 137 of 137 |
| `jest_3` | [4,792](evidence/html-to-markdown/jest_3.raw.txt) | [251](evidence/html-to-markdown/jest_3.strip-tags.txt) | [1,222](evidence/html-to-markdown/jest_3.html2markdown.txt) | 12 of 12 | 5 of 12 | 12 of 12 |
| `jest_4` | [13,674](evidence/html-to-markdown/jest_4.raw.txt) | [2,912](evidence/html-to-markdown/jest_4.strip-tags.txt) | [4,256](evidence/html-to-markdown/jest_4.html2markdown.txt) | 55 of 55 | 48 of 55 | 55 of 55 |
| `jest_5` | [7,582](evidence/html-to-markdown/jest_5.raw.txt) | [1,170](evidence/html-to-markdown/jest_5.strip-tags.txt) | [2,239](evidence/html-to-markdown/jest_5.html2markdown.txt) | 33 of 33 | 22 of 33 | 33 of 33 |
| `jest_6` | [5,747](evidence/html-to-markdown/jest_6.raw.txt) | [455](evidence/html-to-markdown/jest_6.strip-tags.txt) | [1,988](evidence/html-to-markdown/jest_6.html2markdown.txt) | 18 of 18 | 7 of 18 | 18 of 18 |
| `jest_7` | [5,125](evidence/html-to-markdown/jest_7.raw.txt) | [568](evidence/html-to-markdown/jest_7.strip-tags.txt) | [1,698](evidence/html-to-markdown/jest_7.html2markdown.txt) | 22 of 22 | 8 of 22 | 22 of 22 |
| `jekyll_1` | [5,040](evidence/html-to-markdown/jekyll_1.raw.txt) | [922](evidence/html-to-markdown/jekyll_1.strip-tags.txt) | [1,264](evidence/html-to-markdown/jekyll_1.html2markdown.txt) | 26 of 26 | 16 of 26 | 26 of 26 |
| `jekyll_2` | [10,460](evidence/html-to-markdown/jekyll_2.raw.txt) | [2,708](evidence/html-to-markdown/jekyll_2.strip-tags.txt) | [3,128](evidence/html-to-markdown/jekyll_2.html2markdown.txt) | 130 of 130 | 119 of 130 | 130 of 130 |
| `jekyll_3` | [5,809](evidence/html-to-markdown/jekyll_3.raw.txt) | [1,593](evidence/html-to-markdown/jekyll_3.strip-tags.txt) | [2,352](evidence/html-to-markdown/jekyll_3.html2markdown.txt) | 64 of 64 | 26 of 64 | 64 of 64 |
| `jekyll_4` | [3,734](evidence/html-to-markdown/jekyll_4.raw.txt) | [442](evidence/html-to-markdown/jekyll_4.strip-tags.txt) | [751](evidence/html-to-markdown/jekyll_4.html2markdown.txt) | 13 of 13 | 6 of 13 | 13 of 13 |
| `jekyll_5` | [3,534](evidence/html-to-markdown/jekyll_5.raw.txt) | [358](evidence/html-to-markdown/jekyll_5.strip-tags.txt) | [630](evidence/html-to-markdown/jekyll_5.html2markdown.txt) | 10 of 10 | 4 of 10 | 10 of 10 |
| `jekyll_6` | [5,301](evidence/html-to-markdown/jekyll_6.raw.txt) | [1,011](evidence/html-to-markdown/jekyll_6.strip-tags.txt) | [1,650](evidence/html-to-markdown/jekyll_6.html2markdown.txt) | 41 of 41 | 17 of 41 | 41 of 41 |
| `jekyll_7` | [6,439](evidence/html-to-markdown/jekyll_7.raw.txt) | [1,368](evidence/html-to-markdown/jekyll_7.strip-tags.txt) | [1,809](evidence/html-to-markdown/jekyll_7.html2markdown.txt) | 27 of 27 | 21 of 27 | 27 of 27 |
| `guidelines_1` | [2,657](evidence/html-to-markdown/guidelines_1.raw.txt) | [302](evidence/html-to-markdown/guidelines_1.strip-tags.txt) | [492](evidence/html-to-markdown/guidelines_1.html2markdown.txt) | 7 of 7 | 5 of 7 | 7 of 7 |
| `guidelines_2` | [5,264](evidence/html-to-markdown/guidelines_2.raw.txt) | [1,030](evidence/html-to-markdown/guidelines_2.strip-tags.txt) | [1,902](evidence/html-to-markdown/guidelines_2.html2markdown.txt) | 2 of 2 | 2 of 2 | 2 of 2 |
| `guidelines_3` | [3,675](evidence/html-to-markdown/guidelines_3.raw.txt) | [683](evidence/html-to-markdown/guidelines_3.strip-tags.txt) | [990](evidence/html-to-markdown/guidelines_3.html2markdown.txt) | 20 of 20 | 19 of 20 | 20 of 20 |
| `guidelines_4` | [2,662](evidence/html-to-markdown/guidelines_4.raw.txt) | [144](evidence/html-to-markdown/guidelines_4.strip-tags.txt) | [482](evidence/html-to-markdown/guidelines_4.html2markdown.txt) | 10 of 10 | 2 of 10 | 10 of 10 |
| `guidelines_5` | [2,653](evidence/html-to-markdown/guidelines_5.raw.txt) | [302](evidence/html-to-markdown/guidelines_5.strip-tags.txt) | [492](evidence/html-to-markdown/guidelines_5.html2markdown.txt) | 7 of 7 | 5 of 7 | 7 of 7 |
| `guidelines_6` | [4,461](evidence/html-to-markdown/guidelines_6.raw.txt) | [1,255](evidence/html-to-markdown/guidelines_6.strip-tags.txt) | [1,543](evidence/html-to-markdown/guidelines_6.html2markdown.txt) | 14 of 14 | 14 of 14 | 14 of 14 |
| `guidelines_7` | [3,713](evidence/html-to-markdown/guidelines_7.raw.txt) | [885](evidence/html-to-markdown/guidelines_7.strip-tags.txt) | [1,167](evidence/html-to-markdown/guidelines_7.html2markdown.txt) | 21 of 21 | 16 of 21 | 21 of 21 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

## Exact commands

| Item | raw | strip-tags | html2markdown |
|---|---|---|---|
| `aifc` | <code>cat python-3.13.7-docs-html/library/aifc.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/aifc.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/aifc.html</code> |
| `asyncio-platforms` | <code>cat python-3.13.7-docs-html/library/asyncio-platforms.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/asyncio-platforms.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/asyncio-platforms.html</code> |
| `binary` | <code>cat python-3.13.7-docs-html/library/binary.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/binary.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/binary.html</code> |
| `cmdline` | <code>cat python-3.13.7-docs-html/library/cmdline.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/cmdline.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/cmdline.html</code> |
| `concurrent` | <code>cat python-3.13.7-docs-html/library/concurrent.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/concurrent.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/concurrent.html</code> |
| `crypto` | <code>cat python-3.13.7-docs-html/library/crypto.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/crypto.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/crypto.html</code> |
| `distutils` | <code>cat python-3.13.7-docs-html/library/distutils.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/distutils.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/distutils.html</code> |
| `filesys` | <code>cat python-3.13.7-docs-html/library/filesys.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/filesys.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/filesys.html</code> |
| `grp` | <code>cat python-3.13.7-docs-html/library/grp.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/grp.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/grp.html</code> |
| `imghdr` | <code>cat python-3.13.7-docs-html/library/imghdr.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/imghdr.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/imghdr.html</code> |
| `language` | <code>cat python-3.13.7-docs-html/library/language.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/language.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/language.html</code> |
| `modulefinder` | <code>cat python-3.13.7-docs-html/library/modulefinder.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/modulefinder.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/modulefinder.html</code> |
| `nis` | <code>cat python-3.13.7-docs-html/library/nis.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/nis.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/nis.html</code> |
| `pickletools` | <code>cat python-3.13.7-docs-html/library/pickletools.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/pickletools.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/pickletools.html</code> |
| `pyclbr` | <code>cat python-3.13.7-docs-html/library/pyclbr.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/pyclbr.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/pyclbr.html</code> |
| `security_warnings` | <code>cat python-3.13.7-docs-html/library/security_warnings.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/security_warnings.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/security_warnings.html</code> |
| `sunau` | <code>cat python-3.13.7-docs-html/library/sunau.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/sunau.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/sunau.html</code> |
| `termios` | <code>cat python-3.13.7-docs-html/library/termios.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/termios.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/termios.html</code> |
| `tkinter-font` | <code>cat python-3.13.7-docs-html/library/tkinter.font.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/tkinter.font.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/tkinter.font.html</code> |
| `urllib-error` | <code>cat python-3.13.7-docs-html/library/urllib.error.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/urllib.error.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/urllib.error.html</code> |
| `winsound` | <code>cat python-3.13.7-docs-html/library/winsound.html</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" python-3.13.7-docs-html/library/winsound.html</code> | <code>html2markdown &lt; python-3.13.7-docs-html/library/winsound.html</code> |
| `httpx_1` | <code>cat /inputs/httpx_1/httpx_1</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/httpx_1/httpx_1</code> | <code>html2markdown &lt; /inputs/httpx_1/httpx_1</code> |
| `httpx_2` | <code>cat /inputs/httpx_2/httpx_2</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/httpx_2/httpx_2</code> | <code>html2markdown &lt; /inputs/httpx_2/httpx_2</code> |
| `httpx_3` | <code>cat /inputs/httpx_3/httpx_3</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/httpx_3/httpx_3</code> | <code>html2markdown &lt; /inputs/httpx_3/httpx_3</code> |
| `httpx_4` | <code>cat /inputs/httpx_4/httpx_4</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/httpx_4/httpx_4</code> | <code>html2markdown &lt; /inputs/httpx_4/httpx_4</code> |
| `httpx_5` | <code>cat /inputs/httpx_5/httpx_5</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/httpx_5/httpx_5</code> | <code>html2markdown &lt; /inputs/httpx_5/httpx_5</code> |
| `httpx_6` | <code>cat /inputs/httpx_6/httpx_6</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/httpx_6/httpx_6</code> | <code>html2markdown &lt; /inputs/httpx_6/httpx_6</code> |
| `httpx_7` | <code>cat /inputs/httpx_7/httpx_7</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/httpx_7/httpx_7</code> | <code>html2markdown &lt; /inputs/httpx_7/httpx_7</code> |
| `bytes_1` | <code>cat /inputs/bytes_1/bytes_1</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/bytes_1/bytes_1</code> | <code>html2markdown &lt; /inputs/bytes_1/bytes_1</code> |
| `bytes_2` | <code>cat /inputs/bytes_2/bytes_2</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/bytes_2/bytes_2</code> | <code>html2markdown &lt; /inputs/bytes_2/bytes_2</code> |
| `bytes_3` | <code>cat /inputs/bytes_3/bytes_3</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/bytes_3/bytes_3</code> | <code>html2markdown &lt; /inputs/bytes_3/bytes_3</code> |
| `bytes_4` | <code>cat /inputs/bytes_4/bytes_4</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/bytes_4/bytes_4</code> | <code>html2markdown &lt; /inputs/bytes_4/bytes_4</code> |
| `bytes_5` | <code>cat /inputs/bytes_5/bytes_5</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/bytes_5/bytes_5</code> | <code>html2markdown &lt; /inputs/bytes_5/bytes_5</code> |
| `bytes_6` | <code>cat /inputs/bytes_6/bytes_6</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/bytes_6/bytes_6</code> | <code>html2markdown &lt; /inputs/bytes_6/bytes_6</code> |
| `bytes_7` | <code>cat /inputs/bytes_7/bytes_7</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/bytes_7/bytes_7</code> | <code>html2markdown &lt; /inputs/bytes_7/bytes_7</code> |
| `guice_1` | <code>cat /inputs/guice_1/guice_1</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/guice_1/guice_1</code> | <code>html2markdown &lt; /inputs/guice_1/guice_1</code> |
| `guice_2` | <code>cat /inputs/guice_2/guice_2</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/guice_2/guice_2</code> | <code>html2markdown &lt; /inputs/guice_2/guice_2</code> |
| `guice_3` | <code>cat /inputs/guice_3/guice_3</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/guice_3/guice_3</code> | <code>html2markdown &lt; /inputs/guice_3/guice_3</code> |
| `guice_4` | <code>cat /inputs/guice_4/guice_4</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/guice_4/guice_4</code> | <code>html2markdown &lt; /inputs/guice_4/guice_4</code> |
| `guice_5` | <code>cat /inputs/guice_5/guice_5</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/guice_5/guice_5</code> | <code>html2markdown &lt; /inputs/guice_5/guice_5</code> |
| `guice_6` | <code>cat /inputs/guice_6/guice_6</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/guice_6/guice_6</code> | <code>html2markdown &lt; /inputs/guice_6/guice_6</code> |
| `guice_7` | <code>cat /inputs/guice_7/guice_7</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/guice_7/guice_7</code> | <code>html2markdown &lt; /inputs/guice_7/guice_7</code> |
| `jest_1` | <code>cat /inputs/jest_1/jest_1</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/jest_1/jest_1</code> | <code>html2markdown &lt; /inputs/jest_1/jest_1</code> |
| `jest_2` | <code>cat /inputs/jest_2/jest_2</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/jest_2/jest_2</code> | <code>html2markdown &lt; /inputs/jest_2/jest_2</code> |
| `jest_3` | <code>cat /inputs/jest_3/jest_3</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/jest_3/jest_3</code> | <code>html2markdown &lt; /inputs/jest_3/jest_3</code> |
| `jest_4` | <code>cat /inputs/jest_4/jest_4</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/jest_4/jest_4</code> | <code>html2markdown &lt; /inputs/jest_4/jest_4</code> |
| `jest_5` | <code>cat /inputs/jest_5/jest_5</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/jest_5/jest_5</code> | <code>html2markdown &lt; /inputs/jest_5/jest_5</code> |
| `jest_6` | <code>cat /inputs/jest_6/jest_6</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/jest_6/jest_6</code> | <code>html2markdown &lt; /inputs/jest_6/jest_6</code> |
| `jest_7` | <code>cat /inputs/jest_7/jest_7</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/jest_7/jest_7</code> | <code>html2markdown &lt; /inputs/jest_7/jest_7</code> |
| `jekyll_1` | <code>cat /inputs/jekyll_1/jekyll_1</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/jekyll_1/jekyll_1</code> | <code>html2markdown &lt; /inputs/jekyll_1/jekyll_1</code> |
| `jekyll_2` | <code>cat /inputs/jekyll_2/jekyll_2</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/jekyll_2/jekyll_2</code> | <code>html2markdown &lt; /inputs/jekyll_2/jekyll_2</code> |
| `jekyll_3` | <code>cat /inputs/jekyll_3/jekyll_3</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/jekyll_3/jekyll_3</code> | <code>html2markdown &lt; /inputs/jekyll_3/jekyll_3</code> |
| `jekyll_4` | <code>cat /inputs/jekyll_4/jekyll_4</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/jekyll_4/jekyll_4</code> | <code>html2markdown &lt; /inputs/jekyll_4/jekyll_4</code> |
| `jekyll_5` | <code>cat /inputs/jekyll_5/jekyll_5</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/jekyll_5/jekyll_5</code> | <code>html2markdown &lt; /inputs/jekyll_5/jekyll_5</code> |
| `jekyll_6` | <code>cat /inputs/jekyll_6/jekyll_6</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/jekyll_6/jekyll_6</code> | <code>html2markdown &lt; /inputs/jekyll_6/jekyll_6</code> |
| `jekyll_7` | <code>cat /inputs/jekyll_7/jekyll_7</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/jekyll_7/jekyll_7</code> | <code>html2markdown &lt; /inputs/jekyll_7/jekyll_7</code> |
| `guidelines_1` | <code>cat /inputs/guidelines_1/guidelines_1</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/guidelines_1/guidelines_1</code> | <code>html2markdown &lt; /inputs/guidelines_1/guidelines_1</code> |
| `guidelines_2` | <code>cat /inputs/guidelines_2/guidelines_2</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/guidelines_2/guidelines_2</code> | <code>html2markdown &lt; /inputs/guidelines_2/guidelines_2</code> |
| `guidelines_3` | <code>cat /inputs/guidelines_3/guidelines_3</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/guidelines_3/guidelines_3</code> | <code>html2markdown &lt; /inputs/guidelines_3/guidelines_3</code> |
| `guidelines_4` | <code>cat /inputs/guidelines_4/guidelines_4</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/guidelines_4/guidelines_4</code> | <code>html2markdown &lt; /inputs/guidelines_4/guidelines_4</code> |
| `guidelines_5` | <code>cat /inputs/guidelines_5/guidelines_5</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/guidelines_5/guidelines_5</code> | <code>html2markdown &lt; /inputs/guidelines_5/guidelines_5</code> |
| `guidelines_6` | <code>cat /inputs/guidelines_6/guidelines_6</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/guidelines_6/guidelines_6</code> | <code>html2markdown &lt; /inputs/guidelines_6/guidelines_6</code> |
| `guidelines_7` | <code>cat /inputs/guidelines_7/guidelines_7</code> | <code>perl -0777 -pe "s/&lt;(script&#124;style)\b.&#42;?&lt;\/\1&gt;//gs; s/&lt;[^&gt;]&#42;&gt;//g; s/\n\s&#42;\n+/\n/g" /inputs/guidelines_7/guidelines_7</code> | <code>html2markdown &lt; /inputs/guidelines_7/guidelines_7</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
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
