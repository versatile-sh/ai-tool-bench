# A saved page that cannot be fetched again

[`web-page-offline.toml`](../web-page-offline.toml) is the plan and [`rule.md`](rule.md) the rule. Both were frozen before
the first session, with the jobs: [`FROZEN.sha256`](FROZEN.sha256) holds a hash of each file.

It asks what [the first test of pages](../web-page/README.md#the-agent-used-the-network) could not show: how good the
answers from a shorter text are when the agent cannot fetch the page again, as with a page behind a login, on an intranet
or saved. Every session runs behind a gate that leads to the model and nowhere else, and Claude Code's own tools for the
web are turned off. The request says nothing about that.

## What came out of it

The sides are the HTML, our short form and Markdown by html-to-markdown: [fields, choices and links](../../results/work-saved-forms.md)
and [text and tables](../../results/work-saved-text.md). Two readers, who saw no side, judged every answer, and a third one
decided where they differed.

| Saved pages | HTML | Our short form | Markdown |
| --- | --- | --- | --- |
| Right answers about fields, choices and links | 48 of 48 | 46 of 48 | 20 of 48 |
| Right answers about text and tables | 30 of 30 | 28 of 30 | 29 of 30 |

Markdown was cheaper than the HTML and got clearly more wrong about forms. Our form was cheaper than the HTML too, and
that it answers as well is not proven in either part. No session got around the missing network.

## What the test got wrong

- The value that one job asks for, in the page of AdminLTE, also stands as visible text on the page.
- The page of Label has two boxes with the same label, and the question does not say which one it means.
- One of the five requests of the Robust job has garbled words.
- The check of the program counted some refusals that list the options as right, and it failed two right answers. So the
  verdicts of the readers count, not those of the check.
- Both wrong answers about the page of Freedash ran the time of a notice, 9:30 AM, into its text. The question was not
  sharp enough to tell the two apart.

## What changed after the recording

The pages, the requests and the checks stand as [`FROZEN.sha256`](FROZEN.sha256) has them. The declarations of the two
cases changed after the sides were seen: the order of the first two measures and the kind of pages.

## What was counted before the first session

For each job, the text that each side hands over was searched for what the answer needs: the value itself, and for a box
or a choice the mark that says it is on. A text that does not hold it can still be answered from a disk or by a guess,
which is what the sessions show.

| Jobs | HTML | The short form that was tried | Markdown |
| --- | --- | --- | --- |
| 16 about fields, choices, boxes, links and attributes | 16 | 14 | 7 |
| 10 about text, tables and lists | 10 | 10 | 10 |

The kinds of question were fixed in [`rule.md`](rule.md) before the pages were read, and no job was added or dropped after
this count. The wording of the requests was changed after it, until they were as varied as those of real people; what each
asks for stayed.

## Limits

- The pages are application templates from public projects, not pages of a real intranet, and the value that is asked
  for was replaced by an invented one.
- Links are 6 of the 16 jobs about forms.
- 16 and 10 jobs are few: a loss of the answers of one job in three is likely to be seen, one of one job in ten is not.
- One person wrote the questions and their checks. Two programs compute each answer and agree.
- The program of the short form becomes public with Setsuzoku 0.3.0. The first test says
  [how to build it](../web-page/README.md#the-short-form-in-setsuzoku-030).

## The commands

```sh
P="--plan sessions/web-page-offline.toml"
S=.cache/sessions/web-page-offline
go run ./cmd/sessions record $P --part saved-forms --size pilot --out $S-pilot-forms --yes
go run ./cmd/sessions record $P --part saved-text --size pilot --out $S-pilot-text --yes
go run ./cmd/sessions look $P --part saved-forms --size pilot --next final --out $S-pilot-forms
go run ./cmd/sessions look $P --part saved-text --size pilot --next final-text --out $S-pilot-text
go run ./cmd/sessions record $P --part saved-forms --size final --out $S-forms --yes
go run ./cmd/sessions record $P --part saved-text --size final-text --out $S-text --yes
```

`record` runs the check of a job right after each session. The program of the short form has to lie below
`.cache/inputs/v2/local/` under its SHA-256, as [the rule of the first test](../web-page/rule.md) says.
