# The whole job test of a web page

The same page as its HTML, in a short form of ours and as Markdown by html-to-markdown, pasted into 27 jobs.
[The rule](rule.md) was fixed before the first session, and [the result](../../results/work-web-page.md) has all three
sides.

## The short form in Setsuzoku 0.3.0

Our form cost about as much as html-to-markdown, and both were cheaper than the HTML. Setsuzoku 0.3.0 offers our form for
a pasted page with form fields, because [a later test without the network](../web-page-offline/README.md) showed that
Markdown loses what they hold. It offers html-to-markdown for the other pages. The program becomes public with that
release. Until then the address for it in [`web-page.toml`](../web-page.toml) leads nowhere. To build it, take commit
`bddcdcc95f24b04154425aaceaef0a20a7d55137` of <https://github.com/versatile-sh/setsuzoku>, folder `flavors/src/bin/page`.
The tests of this folder and of `web-page-offline` that start a session need that program, so they run only with
`go test -tags dry`.

## The agent used the network

In 15 of the 135 sessions with Markdown a command of the agent asked the internet for something, in 3 of those with our
form and in 1 of those with HTML. Markdown drops the fields of forms: in the jobs about such a field of anime.js and of
Faiss, the agent fetched the live page in all 5 runs with Markdown and answered. So the equal number of right answers
does not show that the text of Markdown holds what a question about a link or a form needs, and it does not show that
our form is of no use there. [A test without the network](../web-page-offline/README.md) was recorded for that afterwards.

## Why 131 runs a side and not 135

Each side was recorded 135 times. In 4 of the 135 rounds a command of one side asked the internet for something that
names the project of the page. [Such a round counts on no side](../../docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet),
so 131 are left on each.

## What changed after the recording

The rule, the pages, the requests and the checks stand as [`FROZEN.sha256`](FROZEN.sha256) has them. Only
[the declaration of the case](cases/web-page.toml) changed after the sides were seen: the names of the two tools and
more sentences in its limits.
