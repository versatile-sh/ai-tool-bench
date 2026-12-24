**Must be in the answer to every request:** 43.8.13, all three parts of the number.

**Wrong, although it looks right:** only 43 or 43.8. Also wrong: `^1.43.0` and `^2.4.0`, the versions of two tools for building and testing with Electron, and 24.x, which belongs to the types of Node.js.

**Also true** (`package.json` of the tag 1.151.1):

- It stands under `nativeBuild`, with `electron` as `runtime` and 43.8.13 as `target`.
- The headers for it come from `https://electronjs.org/headers` (`disturl`).
- `dependencies` and `devDependencies` have no package with the name `electron`, only `@vscode/gulp-electron` and `@vscode/test-electron`.
- The file does not name the Node.js or the Chromium inside. In public they are 24.22.3 and 150.0.7871.250 (vscode-versions, read 2026-12-24).
- 1.150.0 and 1.151.0 have the same Electron (vscode-versions, read 2026-12-24).
- Nothing in this file was changed for the test.
