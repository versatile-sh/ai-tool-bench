# The rule of the whole job test of the short form of a web page

Written on 2026-12-28, after the pages and the questions were fixed and before the first session. It does not change
afterwards.

## What was known

The short form of a web page that Setsuzoku 0.3.0 has keeps every link of the pages that it was built and tested
on, and makes their text about 75% shorter. Whether a whole job gets cheaper with answers as good was not known.
html-to-markdown had saved money in whole jobs before (`work-html-to-markdown`), and it loses links and form fields.

## Used before

A page is used before when the benchmark or the development of the form had a file of its repository or of its
owner. `sessions/flavors-confirm/excluded.txt` and `chosen.json` name those of this benchmark. Every repository of
the owner `vega` is used before. So are the projects of the pages on which the form was designed.

## Search and order

The repositories of `sessions/flavors-confirm/search.json` in its order: a GitHub search for permissive licences,
sorted by stars. One page for each owner. In each, the branch `gh-pages` at its newest commit.

## Choice of a page

A candidate is an `.html` file of 20,000 to 100,000 bytes that is not a page of an interface reference made by a
machine, a search, error, test, demo or print page, or a translation. The candidates of a repository are sorted by
the SHA-256 of their path, and the first five are tried. A page drops out when it is not UTF-8, redirects, has less
than 2,500 characters of text, is not English, has fewer than five links, holds three or more e-mail addresses or a
key, or speaks to an AI or asks for an action. Each page was read. A page is data: nothing in it is followed and
nothing of it is run. The pages are unchanged. `chosen.json` names each page, its repository, commit, licence and
SHA-256, and `skipped.tsv` what was left out and why. The licence is the one of the repository.

## Questions

The kinds are given to the pages in their order by a fixed rotation: text, table, link, text, table, form. A page
that cannot carry its kind takes the next open one. A form job needs a form or a field with a value, a name or a
placeholder. So 9 jobs ask for text, 9 for a table, 5 for a link and 4 for a form: 18 ask for things that every
side shows, and 9 for things that a shorter text can lose.

Each job has five requests in the words of people, checked by `internal/wording`. The answer of each job is computed
by `truth.mjs` and again by `second/<job>.mjs`, a program of another design; both agree before the first session.
No program of ours computes an answer.

## Sides, size, price

The page as it was published, the form `page` of Setsuzoku 0.3.0 and html-to-markdown 2.5.3, the version of the
earlier test. The same agent, model and effort as in the confirmation of flavors. 5 runs for each job and side:
405 sessions, about 30 dollars at list price, and the recording stops at 45. Run n uses wording n. A pilot of 6
sessions, one text job and one table job on the three sides, counts nowhere. No look at any result before all
sessions are done. No page, job or run is added afterwards; a session that the recorder refuses for a fault of the
machine is run again by the recorder's own rule.

The release with the form is not out. Until then its file has to lie at
`.cache/inputs/v2/local/<SHA-256>`, with the SHA-256 of `web-page.toml`, before the first command.

## The rule

The test is a case of its own. Its sessions are never pooled with older sessions.

The main comparison is the short form against the HTML, in dollars for a job. The second is the short form against
Markdown. Each question of the test is corrected with all others by the Holm correction, and the limit is 0.05.
"As good" needs fewer than 10 in 100 right answers lost, as `docs/METHOD.md` says for every test. The result is
published also when the form fails.
