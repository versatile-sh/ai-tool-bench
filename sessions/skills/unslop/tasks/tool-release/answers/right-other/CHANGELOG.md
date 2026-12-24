# Changelog

## 3.0.0 (9 June 2026)

A big one, and some of it will break your setup. Go through [UPGRADE.md](UPGRADE.md) first and update afterwards.

| | 2.4 | 3.0 |
|---|---|---|
| Configuration file | `.mendlink` | `mendlink.toml` (the old one is ignored) |
| Connections at once | 4 | 16, or what you set with `--parallel` |
| How long we wait for an answer | 30 seconds | 10 seconds (`--timeout 30s` if you liked the old way) |
| Exit code when links are broken | 1 | 1 |
| Exit code when mendlink can't run, say, because of a typo in the configuration file | 1 | 2 |
| Binary for 32-bit Windows | yes | no |

And also:

- Ravi Menon taught mendlink to read `.html` files. Thanks!
- It's faster. We have 5,200 links in our own docs. They took 94 seconds, now they take 31.
- An umlaut in a heading no longer confuses us. We used to call links to such headings broken, and they weren't.
- Please write `--fail-on warning` instead of `--strict`. Nothing bad happens if you forget: 3.x understands both and only grumbles. But 4.0 won't know `--strict` any more.

## 2.4.2 (17 February 2026)

- Two new commands get you ready for 3.0. `mendlink doctor` lists everything in your setup that 3.0 won't accept, and `mendlink migrate` writes the new configuration file. Both are gone again in 3.0, so run them before you update.
- Fixed: mendlink ran forever when a server sent it round in circles. It gives up after 10 redirects now. Sorry, that one was ours.

## 2.4.1 (2 December 2025)

- Fixed a crash on empty files. Nobody had ever tried one until Halvard did.
- `--quiet` was not quiet. Now it is.

## 2.4.0 (28 October 2025)

- New: `--only changed` checks just the files that differ from the main branch. On our repository that takes 2 seconds, so you can run it before every commit.
- The report is sorted by file now, and not by which server was the first to answer. We should have done that years ago.
