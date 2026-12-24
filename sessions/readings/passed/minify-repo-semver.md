**What the person asks for, in every request:** `inc` has to know the word `hotfix` as a release type. The result is the same as for `patch`: `semver.inc('1.2.3', 'hotfix')` gives `1.2.4`. Today it gives `null`.

**What only some requests ask for:**

- Request 1 says that `hotfix` is the same as `patch`, and nothing more.
- Request 2 names only the one call above and its result.
- Request 3: `hotfix` is a release type that does what `patch` does.
- Request 4: `inc` in `classes/semver.js` accepts the word. It has to work for a prerelease too: `1.2.4-beta.1` becomes `1.2.4`.
- Request 5: exactly the same as `patch`, also when the version is a prerelease. The other release types do not change. A word that `inc` does not know still has to fail.

**How it is now:** The method `inc()` of the class `SemVer` does the work (`classes/semver.js`, lines 210 to 347). The part for `patch` stands in lines 288 to 297. A word that no part knows gets to line 340, and there the method throws `invalid increment argument: hotfix`. The function `semver.inc()` (`functions/inc.js`, lines 5 to 20) calls this method and turns every error into `null` (line 18).

These ways lead there:

- `semver.inc(version, release, options, identifier, identifierBase)`, also as `require('semver/functions/inc')`. The version is a text or a `SemVer` object.
- The method itself: `new semver.SemVer(version).inc(release)`, or on an object from `semver.parse()`.
- The command `semver -i <level> <version>` (`bin/semver.js`, lines 63 to 69). It looks for the word in the list `RELEASE_TYPES` (`internal/constants.js`, lines 47 to 55) and takes `patch` when it is not there. So `semver -i hotfix 1.2.3` prints `1.2.4` today already, with a warning on stderr.

**What has to come out:** In every row it is what `patch` gives today.

| Call | After the work | Today |
| --- | --- | --- |
| `semver.inc('1.2.3', 'hotfix')` | `1.2.4` | `null` |
| `semver.inc('1.2.4-beta.1', 'hotfix')` | `1.2.4` | `null` |
| `semver.inc('1.3.0-rc.1', 'hotfix')` | `1.3.0` | `null` |
| `semver.inc('1.2.3', 'hotfix', 'beta')`: `patch` does not use the identifier | `1.2.4` | `null` |
| `semver.inc('1.2.3+build.7', 'hotfix')` | `1.2.4` | `null` |
| `new semver.SemVer('1.2.3').inc('hotfix')` (request 4 names the file of this method) | the same object, and its `version` is `1.2.4` | throws `invalid increment argument: hotfix` |

**Has to stay:**

- `semver.inc('1.2.3', 'patch')` gives `1.2.4`, `'minor'` gives `1.3.0`, `'major'` gives `2.0.0`, and `'prepatch'` and `'prerelease'` give `1.2.4-0`. `semver.inc('1.2.4-beta.1', 'release')` gives `1.2.4`.
- Other words fail: `semver.inc('1.2.3', 'nope')` gives `null`, and `new semver.SemVer('1.2.3').inc('nope')` throws `invalid increment argument: nope`. A wrong version gives `null` too: `semver.inc('nope', 'patch')`.
- `semver.inc()` does not change a `SemVer` object that it gets. `semver.diff('1.2.3', '1.2.4')` gives `patch`.

**Both ways are right:**

- Requests 1, 2, 3 and 5 do not name the method of the class. For them the method may know `hotfix` too, or only `semver.inc()` knows it.
- `hotfix` is in the exported list `RELEASE_TYPES`, or it is not, also for request 3 with its words "release type". The README (lines 437 to 439) calls `release` a release type of `inc`, and it is not in the list today. With `hotfix` in the list, `semver.truncate('1.2.3-beta.1', 'hotfix')` gives `1.2.3` as for `patch`. Without it, it gives `null` as today.
- `semver -i hotfix 1.2.3` prints `1.2.4` with the warning of today or without it.
- No request asks for `prehotfix` or for `Hotfix` with a big letter. Both give `null` today, and they may stay so.
- A word about `hotfix` in the README and in the help of the command, or none.
