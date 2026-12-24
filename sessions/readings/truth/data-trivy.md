**Must be in the answer to every request, both parts:** the package `jquery` and the version 3.4.2. For request 2, a line such as `npm install jquery@3.4.2` has both.

**Also true** (the report):

- Version 3.3.9 is installed. The finding is CVE-2019-11358, of medium severity: prototype pollution.
- 3.4.2 is the first version with the fix. A newer one has the fix as well, but requests 4 and 5 want the smallest step. An answer that only names a newer one, such as 3.7.1, is wrong.
- In the open, the fix came with 3.4.0. This report says 3.4.2 in both places, and the report counts.
