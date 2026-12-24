# mendlink

mendlink checks the links in your Markdown and HTML files, so your readers don't end up on a 404 page.

## Install

You need Go 1.23 or newer:

```sh
go install example.org/mendlink@latest
```

If you don't have Go, there are binaries for Linux, macOS and 64-bit Windows on the release page.

## Use it

```sh
mendlink check docs
```

This goes through all files in `docs`, subfolders included, and prints every broken link with its file and line:

```text
docs/install.md:14  404              https://example.org/old-page
docs/api.md:88      no such heading  #errors
2 broken, 3 warnings, 312 fine
```

A warning is a link that still works, but the page has moved for good.

## Options

These are the ones people use most. `mendlink check --help` has the rest.

| Option | Default | Meaning |
|---|---|---|
| `--timeout` | `10s` | how long mendlink waits for an answer |
| `--parallel` | `16` | how many connections it opens at once |
| `--fail-on` | `broken` | with `warning`, a warning counts as an error, too |
| `--no-cache` | off | asks every server again |
| `--only changed` | off | checks just the files that differ from the main branch |

You can also put any of them into `mendlink.toml`. If an option is in both places, the command line wins.

## Exit codes

- `0`: no broken links. There can still be warnings.
- `1`: at least one broken link.
- `2`: mendlink itself couldn't run.

## What it doesn't do

- It can't log in. If a page needs a login, you get a warning and not an error.
- It doesn't run JavaScript, so it misses links that a script puts on the page.
- If a server says 429 (too many requests), we wait and try again, three times at most.

## Cache

mendlink remembers good links for 24 hours in `~/.cache/mendlink`. Broken ones are never cached.

It sends the requests for the links and nothing else. No statistics, no reports.

## Who we are

Three people who do this in their free time. It can take us a few days to answer an issue.

Apache 2.0 licence.
