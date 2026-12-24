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

The licence is Apache 2.0.
