**Must be in the answer to every request, both parts:**

1. The check for updates does not look at `yanked`: `latest` of `fetchProjectIndex` comes from `latestStableVersion`, which sees only the version numbers. So it gives the yanked 0.8.11.
2. The functions that choose a file do look at it, both of them: `latestStableEntry` skips it and gives 0.8.10, and `entryForVersion(entries, "0.8.11")` gives `null`.

For `update-check`, `taken-back` and `support` it is enough to say that the update check can offer it, and to name the two functions that leave it out.

**Also true** (`lib/pypi.js`, `lib/mirrors.js`, `lib/updater.js`; run with the pinned version):

- `parseIndex` reads the attribute `data-yanked` and stores it with every entry.
- `versions` of `fetchProjectIndex` lists the yanked version, too, because it is made from all entries.
- `lib/updater.js` takes `index.latest`.
- `latestStableVersion` gets plain texts, so it cannot know which one was yanked.
