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

- Added `mendlink doctor` and `mendlink migrate` for the move to 3.0.
- Fixed an endless loop with redirects (limit: 10).

## 2.4.1 (2 December 2025)

- Fixed a crash on empty files.
- Fixed `--quiet`.

## 2.4.0 (28 October 2025)

- Added `--only changed`.
- The report is sorted by file.
