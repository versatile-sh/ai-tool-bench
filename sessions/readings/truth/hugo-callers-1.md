**Must be in the answer to every request:** three functions.

1. `pageOutput.Aliases` in `hugolib/page__output.go`
2. `Site.searchBaseURL` in `hugolib/site_search.go`
3. `TargetPaths.RelPermalink` in `resources/page/page_paths.go`

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in line 131, line 182 and line 102. `PrependBasePath` is in `helpers/url.go`, line 159.
- All three pass `false` for `isAbs`. Nobody passes `true`. For request 2 this is useful, but it may be left out.
- No test calls it directly.
