**Must be in the answer to every request:** `Walkway.Walk` in `hugofs/walk.go` calls `Walkway.walk`. Nine functions call `Walkway.Walk`:

1. `Glob` in `hugofs/glob.go`
2. `Walk` in `helpers/path.go`
3. `contentBuilder.mapArcheTypeDir` in `create/content.go`
4. `BaseFs.WatchFilenames` in `hugolib/filesystems/basefs.go`
5. `HugoSites.loadData` in `hugolib/hugo_sites.go`
6. `pagesCollector.collectDirDir` in `hugolib/pages_capture.go`
7. `pagesCollector.handleBundleLeaf` in `hugolib/pages_capture.go`
8. `TranslationProvider.NewResource` in `langs/i18n/translationProvider.go`
9. `Pack` in `modules/npm/package_builder.go`

The list says what has to be tested after the change, so an answer that leaves one of the ten out is wrong. It must be clear which `Walk` is meant, by its type or its file. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- `Walkway.walk` (line 126) also calls itself (line 214). An answer may say so or leave it out.
- The calls: `walk.go`, line 109; then in the order of the list the lines 81, 195, 337, 148, 755, 368, 394, 79 and 152.
- The tests in `hugofs/walk_test.go` and `hugolib/filesystems/basefs_test.go` (line 688) call `Walkway.Walk` too. They may be named or left out.
- "In hugofs" in request 2 says where `Walkway.walk` is. An answer with only the callers inside that package is not enough.

**Looks like it, but is not:** `afero.Walk`, `filepath.Walk` and the walkers in `hugolib/doctree`, which `hugolib/content_map_page.go` uses, are other functions with the same name. Some functions also have a local function `walk`.
