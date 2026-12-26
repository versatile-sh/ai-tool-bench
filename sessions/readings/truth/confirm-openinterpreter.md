**Must be in the answer to every request:** it is lowered, not refused. The expected result is `[["Get-Content","1.0.0"]]`: one command, `Get-Content`, with the argument `1.0.0`.

Request 2 asks only whether it is refused or lowered, so "lowered" is enough there.

**Wrong, although it looks right:** "refused" or `null`. Nearby number cases such as `Write-Output 1.0` expect null, but this case does not.

**Also true** (the fixture):

- The script of the case is `Get-Content 1.0.0`.
- `real_numeric_argument` (`Write-Output 1.0`) and `exponent_numeric_argument` (`Write-Output 1e3`) expect null.
- `leading_zero_numeric_argument` (`Write-Output 01`) expects null too.
- `canonical_numeric_argument` (`Get-Content -TotalCount 100`) is lowered.
