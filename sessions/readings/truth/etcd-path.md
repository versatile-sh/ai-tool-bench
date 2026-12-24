**Must be in the answer to every request:** the two functions between them, in this order.

1. `NewDecoder`
2. `NewDecoderAdvanced`

Both are in `server/storage/wal/decoder.go`. The whole way is `Repair`, `NewDecoder`, `NewDecoderAdvanced`, `fileutil.NewFileBufReader`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- The calls are in `server/storage/wal/repair.go`, line 45, and in `decoder.go`, lines 73 and 63. `NewFileBufReader` is in `client/pkg/fileutil/filereader.go`, line 48.
- `Repair` first opens the last file with `openLast` and wraps it with `fileutil.NewFileReader`. The result is what it gives to `NewDecoder`. These two calls belong to `Repair`, but they do not lead to `NewFileBufReader`.
- For the size of the buffer in request 2: no function on the way takes a size. `NewFileBufReader` calls `bufio.NewReader`, and that uses the standard size of Go (4096 bytes).

**Looks like it, but is not:** the many `marshaler.NewDecoder` in `api/etcdserverpb/gw` belong to another package.
