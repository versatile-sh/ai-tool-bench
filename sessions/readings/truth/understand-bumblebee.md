**Must be in the answer to every request, both parts:**

1. The record carries the name of the alias, `old-lodash`, with version 3.10.1. The name `lodash` is not in it.
2. So a catalog entry for `lodash` 3.10.1 does not match this entry of the `yarn.lock`. The app is not reported from this file alone.

**Also true** (`internal/ecosystem/yarn/yarn.go`, `nameFromYarnHeader`; `internal/exposure/exposure.go`; the scan was run with the pinned version):

- The name is the text in front of the `@` of the first descriptor. The part behind `npm:` is not read for the name.
- The newer format, `"old-lodash@npm:lodash@3.10.1":` with a line `resolution`, gives the alias, too.
- The exposure check compares the ecosystem, the normalized name and the version.
- Another source, such as the `package.json` of the installed package below `node_modules`, can name the real package. An answer may say so; the requests ask about the lock file.
