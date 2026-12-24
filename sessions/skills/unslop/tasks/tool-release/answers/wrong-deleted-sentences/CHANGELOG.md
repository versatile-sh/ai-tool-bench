# Changelog

## 3.0.0 (9 June 2026)

### Highlights

- **Reliable headings:** Links to headings with an umlaut were reported as broken, even when they were fine.

### Breaking Changes

- The configuration file is now called `mendlink.toml`. The old one, `.mendlink`, is no longer read.
- As before, 1 signals broken links. If mendlink itself cannot run, for example because of a mistake in the configuration file, the code is now 2; until now, it was 1 in this case, too.
- There is no longer a binary for 32-bit Windows.

### Deprecated

- The old name still works in every 3.x version, albeit with a notice, and will be removed in 4.0.

## 2.4.2 (17 February 2026)

- Two new commands get you ready for 3.0. `mendlink doctor` lists everything in your setup that 3.0 won't accept, and `mendlink migrate` writes the new configuration file. Both are gone again in 3.0, so run them before you update.
- Fixed: mendlink ran forever when a server sent it round in circles. It gives up after 10 redirects now. Sorry, that one was ours.

## 2.4.1 (2 December 2025)

- Fixed a crash on empty files. Nobody had ever tried one until Halvard did.
- `--quiet` was not quiet. Now it is.

## 2.4.0 (28 October 2025)

- New: `--only changed` checks just the files that differ from the main branch. On our repository that takes 2 seconds, so you can run it before every commit.
- The report is sorted by file now, and not by which server was the first to answer. We should have done that years ago.
