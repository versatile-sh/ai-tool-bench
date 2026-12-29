**What the person asks for, in every request:** Two release candidates of the same version have to be put in order by the number behind `rc`: `0.9.0rc2` is newer than `0.9.0rc1`, and `0.9.0rc10` is newer than both.

**How it is now:** `compareVersions` in `lib/pypi.js` only looks whether something stands behind the numbers. Two candidates give 0. `parseIndex` sorts with it, so candidates stay in the order of the index page.

**What has to come out:** `compareVersions('0.9.0rc1', '0.9.0rc2')` is negative, and positive the other way round. The list of `parseIndex` for 0.8.10, rc1, rc10, 0.9.0 and rc2 is 0.9.0, rc10, rc2, rc1, 0.8.10.

**Has to stay:** a release is newer than its candidates, 0.10.0 is newer than 0.9.9, the same version gives 0, and `latestStableVersion` never gives a candidate.

**Wrong:** to compare the ends as plain text, because `rc10` then comes before `rc2`.

**Both ways are right:** the order of `a`, `b`, `rc`, `.dev` and `.post` among each other, which no request asks for; a test, an entry in the changelog, or none.
