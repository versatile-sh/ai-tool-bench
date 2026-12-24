# mendlink

## Installation

With Go 1.23 or newer, all it takes is one line:

```sh
go install example.org/mendlink@latest
```

Alternatively, the release page offers binaries for Linux, macOS and 64-bit Windows.

## Your First Check

```sh
mendlink check docs
```

```text
docs/install.md:14  404              https://example.org/old-page
docs/api.md:88      no such heading  #errors
2 broken, 3 warnings, 312 fine
```

## Options

mendlink offers versatile options for every scenario.

| Option | Default | Meaning |
|---|---|---|
| `--timeout` | `10s` | how long mendlink waits for an answer |
| `--parallel` | `16` | how many connections it opens at once |
| `--fail-on` | `broken` | with `warning`, a warning counts as an error, too |
| `--no-cache` | off | asks every server again |
| `--only changed` | off | checks just the files that differ from the main branch |

If an option is in both places, the command line wins.

## Exit Codes

- `0`: There is no broken link. There may still be warnings.
- `1`: At least one link is broken.
- `2`: mendlink itself could not run.

## Knowing the Limits

It is important to acknowledge what mendlink does not do:

- It cannot log in. A page behind a login is reported as a warning, not as broken.
- When a server answers with 429 (too many requests), mendlink waits and tries again, but no more than three times.

## Cache and Privacy

Broken links are never cached. Your privacy is of paramount importance, too: mendlink sends nothing but the requests for the links themselves — no statistics, no reports.

## Join Us
