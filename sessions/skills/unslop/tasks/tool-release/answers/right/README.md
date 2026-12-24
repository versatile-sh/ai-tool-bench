# mendlink

mendlink is a command line tool that finds the broken links in your Markdown and HTML files before your readers do.

## Installation

You need Go 1.23 or newer:

```sh
go install example.org/mendlink@latest
```

Or take a binary from the release page. We have one for Linux, one for macOS and one for 64-bit Windows.

## Your first check

```sh
mendlink check docs
```

This checks every file in `docs` and in all its subfolders. For each broken link you get the file and the line:

```text
docs/install.md:14  404              https://example.org/old-page
docs/api.md:88      no such heading  #errors
2 broken, 3 warnings, 312 fine
```

A warning is a link that works but leads to a page that has moved for good.

## Options

These are the ones that people need most. `mendlink check --help` shows all of them.

| Option | Default | Meaning |
|---|---|---|
| `--timeout` | `10s` | how long mendlink waits for an answer |
| `--parallel` | `16` | how many connections it opens at once |
| `--fail-on` | `broken` | with `warning`, a warning counts as an error, too |
| `--no-cache` | off | asks every server again |
| `--only changed` | off | checks just the files that differ from the main branch |

You can also write options into `mendlink.toml`. If an option is in both places, the command line wins.

## Exit codes

- `0`: no broken links. There may be warnings.
- `1`: at least one broken link.
- `2`: mendlink itself could not run.

## What it can't do

- It can't log in. If a page is behind a login, you get a warning. mendlink doesn't call the link broken.
- It doesn't run JavaScript. If a script adds links to a page, mendlink won't see them.
- Some servers answer with 429 (too many requests). mendlink then waits and tries again, three times at most.

## Cache and privacy

mendlink remembers good links for 24 hours in `~/.cache/mendlink`. It never remembers broken ones.

It sends the requests for the links and nothing else. No statistics, no reports.

## Who makes this

Three of us, in our free time. If you open an issue, it may take a few days until you get an answer.

The licence is Apache 2.0.
