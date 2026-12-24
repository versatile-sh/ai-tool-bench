# Changelog

## 3.0.0 (9 June 2026)

Please read [UPGRADE.md](UPGRADE.md) before you update. Some of these changes will break your setup if you don't.

New:

- mendlink opens 16 connections at once instead of 4. The 5,200 links in our own documentation take 31 seconds now. With 2.4 it was 94. If 16 is not right for you, choose another number with `--parallel`.
- It also reads `.html` files. Ravi Menon wrote that part.
- Links to headings with an umlaut were reported as broken when they were fine. Fixed.

Different from 2.4:

- The configuration file is called `mendlink.toml`. We don't read `.mendlink` any more.
- mendlink waits 10 seconds for an answer, not 30. With `--timeout 30s` you get the old limit back.
- The exit code is 2 if mendlink itself can't run, for example because there is a mistake in the configuration file. That used to be 1 as well. Now 1 only means broken links.
- No more binary for 32-bit Windows.

On its way out:

- `--strict` is called `--fail-on warning` now, because that's what it does. The old name works in all 3.x versions, but it prints a notice. It will be gone in 4.0.

## 2.4.2 (17 February 2026)

- Two new commands get you ready for 3.0. `mendlink doctor` lists everything in your setup that 3.0 won't accept, and `mendlink migrate` writes the new configuration file. Both are gone again in 3.0, so run them before you update.
- Fixed: mendlink ran forever when a server sent it round in circles. It gives up after 10 redirects now. Sorry, that one was ours.

## 2.4.1 (2 December 2025)

- Fixed a crash on empty files. Nobody had ever tried one until Halvard did.
- `--quiet` was not quiet. Now it is.

## 2.4.0 (28 October 2025)

- New: `--only changed` checks just the files that differ from the main branch. On our repository that takes 2 seconds, so you can run it before every commit.
- The report is sorted by file now, and not by which server was the first to answer. We should have done that years ago.
