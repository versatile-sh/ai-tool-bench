**What the person asks for, in every request:** The scan of a `yarn.lock` has to give the version of the entry itself, also when the entry depends on a package that is called `version`.

**How it is now:** `parseYarnLock` in `internal/ecosystem/yarn/yarn.go` takes every line below an entry that starts with `version ` or `version:`. The last one wins, so the range of the dependency replaces the version.

**What has to come out:** `board2d` with `version "1.0.0"` and the dependency `version "^0.1.0"` is reported as `1.0.0`, not as `^0.1.0`.

**Plain without being said:** the same in the newer format (`version: 1.0.0`), and for a line below `optionalDependencies` or `peerDependencies`. The package `version` itself, when it has an entry, is reported with its own version.

**Has to stay:** all other entries, their names and their order.

**Both ways are right:** taking the first line, or looking at how deep the line stands; a test, or none.
