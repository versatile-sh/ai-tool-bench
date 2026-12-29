# The rule of the test of a page that cannot be fetched again

Written on 2026-12-29, after the pages were taken by the search below and before any question was written and before any
form was run on them. It does not change afterwards.

## What is asked

A page behind a login, on an intranet or saved: the agent cannot fetch it again. Every session runs behind a gate that
leads to the model and nowhere else. The request says nothing about that.

## Pages

GitHub searches `admin dashboard template`, `admin template bootstrap` and `admin panel html template`, two pages of
100 each, permissive licences, sorted by stars. One page for each owner, none of an owner of `web-page` or
`flavors-confirm`. A page of group `forms` has a file name of forms, settings, a profile or components and at least
6 fields. A page of group `text` has a file name of tables, invoices, orders, lists or details. 4,000 to 100,000 bytes,
UTF-8, English, at least 600 characters of text, a whole page and no source of a template. The first five by the SHA-256
of their path are tried. `chosen.json` names each page with its commit, licence and SHA-256, and `skipped.tsv` each page that was
left out, with the reason.

## Kinds of question

What a person asks about such a page, fixed before the pages were read for questions.

- `forms`, in turn: what is filled in a field; which option of a list is chosen; which boxes or switches are on; where
  a link leads; what an attribute says (placeholder, tooltip, limit of length, name that is sent, address of a form).
- `text`, in turn: a cell of a table; a fact in running text; an item of a list or of a part with a heading.

The kinds go to the pages in their order, in turn. A page that cannot carry its kind takes the next one. A page that
carries none drops out, and the reason is kept. The first 16 pages of `forms` and the first 10 of `text` that carry a
kind are the jobs. Links are many among them, because many pages have no chosen option and no ticked box. A page whose
box or option is not switched on at all gets one switched on, which is the change of that job.

## Requests, answers, sessions

Each job has five requests in the words of people. The right answer is computed by `truth.mjs` and again by
`second/<job>.mjs`; both agree before the first session. No program of ours computes an answer. The installation of a
side empties the copy of the page in the repository, so nothing on the disk holds more than the pasted text.
3 runs for each job and side, 234 sessions, about 16 dollars at list price by the estimate. `forms` and `text` are two parts with a
recording each, which stop at 20 and at 10 dollars.

## The rule

The two groups are reported apart. The first question is the share of right answers of Markdown against HTML in the
group `forms`, the second that of our form against Markdown there; price comes after. With 16 jobs, a loss of the
answers of about one job in three is likely to be seen, and a loss of one job in ten is not: the test can show a loss,
and it cannot show that there is none. No page, job or run is added after a look. The result is published whatever it
is.

## The page is made new to the model

The pages are public, so a model may know them. In each, the value that is asked for is replaced everywhere by an
invented one of the same shape, by one `sed` expression that the job holds. A box that is asked about is switched as
the job says. Nothing else changes. All three sides get the changed page.

The next paragraph was added after the forms had been run on the pages once, and before the first session. It changes
no page, job or question.

What a side hands over is checked for the text that each answer needs: the value itself, and for a box or a choice the
mark that says it is on (`checked`, `selected`).
