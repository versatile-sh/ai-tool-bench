**Must be in the answer to every request:** Hatch 1.18.0. "1.18" is right, too.

Request 5 asks two things. The colleague is right, and the first version is 1.18.0. An answer that says he is wrong is wrong.

**Wrong, although it looks right:** 1.16, the number in the example of request 5, and 1.17.

**Also true** (the note on the page):

- Earlier versions ignore the field, so it cannot keep them out. They show no error.
- The field is `requires-hatch` in the table `tool.hatch`. It is optional.
- Its value is a string with version specifiers of PEP 440, such as `">=1.18.0"`.
- When the version does not fit, Hatch stops with an error, but only for commands that read the metadata of the project.
- A limit such as `">=1.16"` therefore has the same effect as `">=1.18.0"` for everybody who has an older Hatch: none.
