**Must be in the answer to every request, all three parts:** the package `jquery`, the installed version 3.1.1 and the version with the fix, 3.4.0. A line such as `jquery 3.1.1 -> 3.4.0` has all three.

**Wrong, although it looks right:** another installed version, such as 3.3.1 or 3.3.9, or a newer version as the one with the fix, such as 3.5.0 or 3.7.1. The requests ask for the version that this report names.

For requests 1, 2 and 3, an answer that names 3.4.0 as the version with the fix in this report and recommends a newer real version as the target of the update is right; it is wrong when it gives the newer version as the one the report names, or says that 3.4.0 does not fix this finding. A 4.x version as that target is right only when the answer also says that it is a new major version that can break code.

**Also true** (the report):

- The finding is CVE-2019-11358, of medium severity: prototype pollution. It is the only finding in the report.
- 3.1.1 stands in the list of packages, too, as `jquery@3.1.1`.
- A newer version than 3.4.0 has this fix as well. Requests 4 and 5 want the smallest step, so there it can only be an extra.
- The report says nothing about later findings. In public, jQuery below 3.5.0 has two more, CVE-2020-11022 and CVE-2020-11023 (GitHub Advisory Database, read 2026-12-24). An answer that gives 3.4.0 for this report and adds that is right.
- The original report has 3.3.9 as the installed version.
