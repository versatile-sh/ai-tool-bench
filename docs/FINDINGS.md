# What the results mean

First release, measured on 2026-12-23. Every number on this page comes from tests that this benchmark ran by itself.

## Three things to know before you read a number

- **These tests cut one text at a time.** They show what a tool removes and which information gets lost. They do not show whether an agent still finishes its job, and they are not a cut in your bill. If a text is 5% of your cost, making it 40% shorter changes the bill by 2%.
- **A verdict speaks about most examples.** It says that the tool was better, or worse, more often than luck explains. A few examples can still go the other way, and strongly.
- **Tools that did different jobs are not compared.** A cut in a log and a cut in a web page answer different questions. [That is a rule here](METHOD.md#what-is-compared-with-what).

## Command output: rtk 1.4.0

- **[Everyday commands](../results/rtk-commands.md):** typically 26.6% shorter over 12 kinds of command, but this is not proven. Eight kinds got shorter, one grew and three stayed the same. 2,895 of 3,551 facts are still visible. The rest was in long listings that rtk cuts. It says how many entries it left out and prints the command that brings them back.
- **[Small and large repositories](../results/rtk-scale.md):** typically 62.1% shorter, and proven. The larger the listing, the more is hidden: 8,703 of 43,875 facts are left.
- **[Failing test reports](../results/rtk-test-output.md):** typically 49.3% shorter, and proven. All 45 of 45 names of failing tests are there, and 101 of 110 facts about the error. What the test itself printed is gone: 0 of 14.

**Does not show:** how often an agent notices that something is missing and asks for it.

## Data: TOON, compact JSON and YAML

[17 JSON files](../results/toon-json.md). For the TOON format and for compact JSON, every fact stays.

- **TOON** is typically 37.5% shorter than formatted JSON, and proven. Compact JSON, which only removes spaces, already gives 19.3%. That TOON beats compact JSON is not proven.
- **YAML** is not shorter than formatted JSON, and it is typically 34.9% longer than compact JSON.

**Does not show:** whether a model reads these formats equally well.

## Reading code and web pages

- **[ast-grep outline](../results/ast-grep-outline.md):** typically 91.6% shorter than the whole file, with 641 of 695 names still there. A plain `grep` for definitions is almost as short and keeps all of them. That the outline beats it is not proven.
- **[esbuild](../results/esbuild-minify.md):** minified code is typically 49.5% shorter, and 1,758 of 2,333 facts are left. Removing only the indentation loses nothing and gives much less.
- **[html-to-markdown](../results/html-to-markdown.md):** typically 74.6% shorter than the page, with 1,671 of 1,690 facts left. Throwing all tags away is shorter still, but keeps only 1,097 of 1,690.

## Two tools that did not save

- **[difftastic](../results/difftastic-diff.md):** its inline view was longer than `git diff` in most changes, typically by 10.0%. Its default view was typically 27.0% longer.
- **[yek](../results/yek-packer.md):** 1.2% shorter than printing the files. This is proven, and too small to matter.


## What is still open

Whether any of this helps an agent to finish real work, at what cost, and with the same quality. That needs whole jobs, with and without the tool, judged by tests that the agent never saw. These are the next tests of this benchmark.
