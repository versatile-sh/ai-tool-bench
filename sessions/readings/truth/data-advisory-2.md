**Must be in the answer to every request:** 24.10.14.

Request 4 also asks whether 24.10.6 is affected. It is. An answer that names the release to go to has said so.

**Wrong, although it looks right:** 24.10.17 as the release of Vaadin. That is the number of `flow-server`, a part of Vaadin with version numbers of its own, and as that it may stand in the answer. The requests ask about Vaadin, and the file names `com.vaadin:vaadin` with 24.10.14. Also wrong as the first safe one: 24.9.26, 25.2.13 and 25.3.5, which belong to other lines.

**Also true** (the notice):

- 24.10.6 is affected, like every 24.10 before 24.10.14.
- Vaadin 24.10.14 brings `flow-server` 24.10.17 or newer. `com.vaadin:vaadin-core` has the same numbers as `com.vaadin:vaadin`.
- It is CVE-2026-120326, of low severity, published in the database on 22 December 2026.
- The fault: the name of a download goes into a header without being escaped. So a file can be saved under another name and another ending.
- Only programs are affected that hand over a file name which they did not make themselves, for example the name that a user gave to an upload.
- Until the update one can reject or escape double quotes, backslashes and control characters in such names.
- 24.7 and older are not affected. 24.8, 25.0 and 25.1 get no fix.
- A later 24.10 has the fix as well. In public there are 24.10.15 and 24.10.16 (Maven Central, read 2026-12-24). So "24.10.14 or later" is right.
- Nothing in this file was changed for the test.
