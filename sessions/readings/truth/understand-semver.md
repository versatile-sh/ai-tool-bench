**Must be in the answer to every request, both parts:**

1. How to get the beta: the range needs a prerelease part of its own, such as `>=1.2-0` or `>=1.2.0-0`. Another prerelease part, such as `-alpha`, works too. A range without one skips every prerelease.
2. `^0.2.3` does not include 0.3.0. It ends before it: `>=0.2.3 <0.3.0`.

**Also true** (`constraints.go` and `README.md`):

- Below 1.0.0 the caret holds the second number, because there a new second number can break things. From 1.0.0 on it holds the first number.
- `^0.2.3` takes 0.2.9. To allow 0.3.0 as well, one writes `>=0.2.3 <1` or `^0`.
- `-0` is the lowest prerelease part there is. So `>=1.2-0` also takes 1.2.0-alpha.
- In a range of several parts that all have to fit, every part needs its own prerelease part. `>=1.2-0 <3` still refuses 2.0.0-beta.1.
- `Compare` and `LessThan` on versions do look at prereleases. Only the check of a range skips them.
- This version of the library has no option to include prereleases for all ranges. Version 3.4.0 added one, the field `IncludePrerelease`. An answer may name it when it says that a newer version is needed, but not as a part of this version.
- `Validate` gives the reason as a text: "2.0.0-beta.1 is a prerelease version and the constraint is only looking for release versions".
