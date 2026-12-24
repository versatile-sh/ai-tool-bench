**Must be in the answer to every request:** `ReadDir` in `client/pkg/fileutil/read_dir.go` calls `applyOpts` and is the only one. Eight functions call `ReadDir`:

1. `CreateDirAll`, `DirEmpty` and `RemoveMatchFile` in `client/pkg/fileutil/fileutil.go`
2. `readDirWithSuffix` in `client/pkg/fileutil/purge.go`
3. `identifyDataDirOrDie` in `server/etcdmain/etcd.go`
4. `Snapshotter.DBFilePath` in `server/etcdserver/api/snap/db.go`
5. `Exist` and `readWALNames` in `server/storage/wal/util.go`

The person wants no surprises and all modules, so an answer that leaves one of the nine out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- `Exist` of the package `wal` (line 31) is the only one outside the tests that passes an option, `WithExt(".wal")`. All others call `ReadDir` with the folder alone.
- The other lines: 76, 95 and 150 in `fileutil.go`, 113 in `purge.go`, 196 in `etcd.go`, 99 in `db.go`, 73 in `util.go`. `ReadDir` calls `applyOpts` in line 46.
- Test code uses it too, for example `tests/robustness/report/wal.go` (line 369) and `tests/e2e/v2store_deprecation_test.go`. It may be named or left out.

**Looks like it, but is not:** other types have a method `applyOpts` too: `Op`, `LeaseOp`, `ListenerOptions` and `ClusterOptions`. Their callers, such as `OpGet` or `OpPut`, have nothing to do with this one. `os.ReadDir` in `tools/etcd-dump-logs/raw.go` is the function of Go itself. `fileutil.Exist` is not the `Exist` meant here.
