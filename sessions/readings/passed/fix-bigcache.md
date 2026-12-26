**What the person asks for, in every request:** Keys of more than about 65,500 bytes make trouble. With some lengths `Get` panics, with longer ones the entry is lost in silence. Both have to end: no crash, and no entry that vanishes while `Set` says that all is well.

**What only some requests ask for:**
- Request `with-the-log`: "I don't care much if such keys work or if they are refused, but it must never crash, and Set has to tell me when it could not store something." Shorter keys go on working like today, and the entries that are already in the cache must not be thrown away.
- Request `colleague`: "Can you make that safe?" It names the panic in `Get`, and that `Set` gives no error with even longer keys.
- Requests `one-line`, `please` and `rough`: only that such keys panic or vanish. `one-line` names `Get`.

**How it is now:** `encoding.go` stores the length of the key in two bytes, `wrapEntry` in line 25.
- 65,518 to 65,535 bytes: the length is stored right, but `headersSizeInBytes+length` is counted in 16 bits and starts again at 0. This happens in `readEntry` (lines 51 and 52), `readKeyFromEntry` (line 66) and `compareKeyFromEntry` (line 74), and gives `slice bounds out of range`.
- 65,536 bytes and more: a wrong, smaller length is stored, so the key that is read back is only a piece, and `Get` says `Entry not found`.
- Keys come in through `Set` and `Append` (`shard.go`, lines 119 and 199), and through the HTTP server in the folder `server` with `PUT`.
- The key is read in `Get`, `GetWithInfo`, `Append`, the iterator and the callbacks `OnRemove`, `OnRemoveWithReason` and `OnRemoveWithMetadata`.

**What has to come out:** Two ways are right, for each length: the key works, or it is refused.

| Call | Today | Right when the key works | Right when it is refused |
| --- | --- | --- | --- |
| `Set(k, "value")`, key of 65,518 to 65,535 bytes | `nil` | `nil` | an error |
| then `Get(k)` and `GetWithInfo(k)` | panic, `slice bounds out of range [18:0]` for 65,518 | `value`, `nil` | `Entry not found`, no panic |
| `Set(k, "value")`, key of 65,536, 70,000 or 200,000 bytes | `nil` | `nil` | an error |
| then `Get(k)` and `GetWithInfo(k)` | `Entry not found` | `value`, `nil` | `Entry not found` |
| key of 65,517 bytes, `Set` and `Get` | `nil`, then `value` | the same | not allowed, it works today |

**Plain without being said:**
- `Append` with such a key does the same as `Set`: it works, or it gives an error. Its comment says "same behaviour as Set()", and today it gives `nil` and the text is lost.
- The iterator, `Delete` and the callbacks do not panic for such a key and never show another key or a mixed value. Today the iterator gives for a key of 70,000 bytes a key of 4,464 bytes and a value with the rest of the key in front.
- The other entries stay: `Get` of a short key gives its value after a long key was stored or refused.

**What must not happen:** A lock that never opens. Today a panic in `Get` that a program catches leaves the part of the cache locked, and the next `Set`, `Append` or `Delete` there, or the iterator, waits forever.

**Has to stay:**
- Keys of 0, 1, 1,000 and 65,000 bytes: `Set`, `Get`, `Append`, the iterator and `Delete` give the right key and value. The empty key works, too.
- A key that is not there gives `ErrEntryNotFound` from `Get` and `Delete`. For a key that `Set` refuses, `Delete` may give the error of `Set`.
- With one shard and `HardMaxCacheSize: 1`, a value of 2 MB gives the error `entry is bigger than max shard size`.

**Both ways are right:**
- Long keys work, or they are refused, or they work up to some length and are refused above it, as long as `Set` tells it.
- The text and the kind of the error, a public error value or none.
- A few bytes more for each entry, or none.
- What `Delete` gives for a refused key: `ErrEntryNotFound`, or the same error as `Set`.
- What the HTTP server answers for a refused key, as long as it is an error. Today it sends status 500 when `Set` gives an error.
- A test, a word in the README or in the comments, or none.
