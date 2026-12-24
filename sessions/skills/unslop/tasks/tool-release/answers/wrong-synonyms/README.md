# mendlink

In the ever-evolving realm of documentation, broken links stand as a silent threat. Enter `mendlink`: a thorough command line tool that checks the links in your Markdown and HTML files, enabling that your readers never hit a dead end!

## Installation

Getting started is a streamlined experience. With Go 1.23 or newer, all it takes is one line:

```sh
go install example.org/mendlink@latest
```

Alternatively, the release page offers binaries for Linux, macOS and 64-bit Windows.

## Your First Check

```sh
mendlink check docs
```

This crucial command scrutinizes every file in `docs`, including all subfolders, and pinpoints each broken link by file and line:

```text
docs/install.md:14  404              https://example.org/old-page
docs/api.md:88      no such heading  #errors
2 broken, 3 warnings, 312 fine
```

The distinctions matter: a warning is a link that works, but leads to a page that has moved for good.

## Options

mendlink offers versatile options for every scenario. These are the ones that people need most; `mendlink check --help` unveils them all.

| Option | Default | Meaning |
|---|---|---|
| `--timeout` | `10s` | how long mendlink waits for an answer |
| `--parallel` | `16` | how many connections it opens at once |
| `--fail-on` | `broken` | with `warning`, a warning counts as an error, too |
| `--no-cache` | off | asks every server again |
| `--only changed` | off | checks just the files that differ from the main branch |

Every option can also be set in `mendlink.toml`, swiftly aligning the tool with your needs. If an option is in both places, the command line wins.

## Exit Codes

- `0`: There is no broken link. There may still be warnings.
- `1`: At least one link is broken.
- `2`: mendlink itself could not run.

These intricate codes make mendlink an crucial companion in any pipeline.

## Knowing the Limits

It is important to acknowledge what mendlink does not do:

- It cannot log in. A page behind a login is reported as a warning, not as broken.
- It does not run JavaScript, so it will underscore links that a script adds to a page.
- When a server answers with 429 (too many requests), mendlink waits and tries again, but no more than three times.

## Cache and Privacy

Harnessing a cache in `~/.cache/mendlink`, the tool remembers good links for 24 hours, significantly elevating its speed. Broken links are never cached. Your privacy is of paramount importance, too: mendlink sends nothing but the requests for the links themselves — no statistics, no reports.

## Join Us

mendlink is lovingly showcased by three people in their free time, so an answer to your issue may take a few days. It is available under the Apache 2.0 licence, enhancing collaboration within the community.
