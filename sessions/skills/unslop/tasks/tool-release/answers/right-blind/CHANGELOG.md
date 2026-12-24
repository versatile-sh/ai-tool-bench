# Changelog

## 3.0.0 (9 June 2026)

Read [UPGRADE.md](UPGRADE.md) before you update. A few things break.

- Faster: mendlink opens 16 connections at once now, not 4. Our own docs have 5,200 links, and checking them went from 94 seconds to 31. If 16 is wrong for you, set `--parallel`.
- New: mendlink reads `.html` files as well as Markdown. Ravi Menon wrote that.
- Fixed: links to headings with an umlaut were reported as broken when they weren't.

What breaks:

- The configuration file is called `mendlink.toml` now. We don't read the old `.mendlink` any more.
- We wait 10 seconds for an answer, not 30. If you want the old limit back, use `--timeout 30s`.
- Exit code 2 is new. It means mendlink itself couldn't run, say because of a mistake in the configuration file. That used to be 1 as well. Broken links are still 1.
- No more binary for 32-bit Windows.

On its way out:

- `--strict` is now `--fail-on warning`, because that says what it does. The old name works in every 3.x version and prints a notice. In 4.0 it's gone.

## 2.4.2 (17 February 2026)

- Two new commands get you ready for 3.0. `mendlink doctor` lists everything in your setup that 3.0 won't accept, and `mendlink migrate` writes the new configuration file. Both are gone again in 3.0, so run them before you update.
- Fixed: mendlink ran forever when a server sent it round in circles. It gives up after 10 redirects now. Sorry, that one was ours.

## 2.4.1 (2 December 2025)

- Fixed a crash on empty files. Nobody had ever tried one until Halvard did.
- `--quiet` was not quiet. Now it is.

## 2.4.0 (28 October 2025)

- New: `--only changed` checks just the files that differ from the main branch. On our repository that takes 2 seconds, so you can run it before every commit.
- The report is sorted by file now, and not by which server was the first to answer. We should have done that years ago.
