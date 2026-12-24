# mendlink

Checks the links in Markdown and HTML files, so that you find the broken ones before somebody else does.

```sh
go install example.org/mendlink@latest
mendlink check docs
```

The first line needs Go 1.23 or later. If you have no Go, the release page has ready-made programs for Linux, macOS and Windows (64-bit only).

The second line goes through `docs` with everything below it and prints something like this:

```text
docs/install.md:14  404              https://example.org/old-page
docs/api.md:88      no such heading  #errors
2 broken, 3 warnings, 312 fine
```

You see the file, the line and what's wrong. Warnings are for links that still work although the page has a new address for good.

In a script, look at the exit code. It is 0 when nothing is broken (warnings don't matter), 1 when something is, and 2 when mendlink didn't even get to run.

## What you can change

| Write | and mendlink | Without it |
|---|---|---|
| `--timeout` | waits longer or shorter for an answer | `10s` |
| `--parallel` | opens more or fewer connections at once | `16` |
| `--fail-on` | is stricter: with `warning`, warnings are errors as well | `broken` |
| `--no-cache` | asks every server again | |
| `--only changed` | looks only at files that differ from the main branch | |

There are more, but you'll rarely need them. See `mendlink check --help`.

If you're tired of typing options, put them into `mendlink.toml`. What you type still beats what's in the file.

## Good to know

mendlink has no password for anything. If a page wants a login, you get a warning, because we can't tell whether the link is any good. Links that JavaScript puts on a page are invisible to it. And if a server says 429, "too many requests", it waits a bit and asks again, up to three times.

A link that was fine is not checked again for 24 hours. The list of those is in `~/.cache/mendlink`. Broken links don't get on that list.

Nobody is watching you. mendlink asks the servers for the links and talks to no one else. We don't collect statistics and we don't get reports.

## Us

We're three people and we do this after work, so give us a few days when you write an issue.

Apache 2.0
