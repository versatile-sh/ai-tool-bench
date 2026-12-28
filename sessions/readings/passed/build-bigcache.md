**What the person asks for, in every request:** Two new methods on `BigCache`: `SaveFile(path)` writes the cache to a file, and `LoadFile(path)` reads it back after a restart. The entries are login sessions. An entry must end at the time at which it would have ended without the restart.

**What only some requests ask for:**
- Request `server-story`: "an entry keeps the time at which it was written, and what is too old stays out. If the file is damaged I want an error and no crash." "Only the standard library, no new dependencies." The file lies "on the same server that some other teams use too". The iterator and a test are ideas there ("probably", "would be nice too") and no conditions.
- Requests `server-story`, `deploy` and `middle-please`: both methods return an error. The first one gives the exact lines: `func (c *BigCache) SaveFile(path string) error` and the same for `LoadFile`.
- Request `middle-please`: "Expired sessions stay gone and the others get no extra time."
- Requests `one-wish` and `can-you` name only the two methods and the age.

**How it is now:** Nothing of this kind exists. What belongs to it:
- `iterator.go`: `Iterator()` with `SetNext` (line 63) and `Value` (line 140) gives `Key()`, `Value()` and `Timestamp()`, the second at which the entry was written.
- `shard.go`: `set` (line 119) always writes the time of now. An entry is too old when its age is at least `LifeWindow` (`isExpired`, line 283). The time counts in whole seconds.
- `cleanUp` (line 291) takes entries away from the oldest end and stops at the first one that is still good. It runs only with `CleanWindow`. Without it `Get` still gives an old entry, and `GetWithInfo` gives it with the status `Expired`.

**What has to come out:** `LifeWindow` is 4 seconds and `CleanWindow` 1 second. `old` is written at 0 s and `young` at 2 s. Saved at 2 s and loaded into a new cache at once.

| Step | Right |
| --- | --- |
| `SaveFile(path)`, then `LoadFile(path)` | both give `nil` |
| `Get("old")`, `Get("young")` after it | their values, byte for byte |
| at about 5 s | `old` is gone (`Entry not found`), `young` is there |
| at about 7 s | `young` is gone, too |
| loaded when `old` is already 4 s old | `young` is there. In `server-story` and `middle-please`, `old` is not there. In the other three it may be there until the next clean up, about a second later |
| the times of the entries in the iterator | the same `Timestamp()` as before |
| request `server-story`: the file is cut off or its content was changed | `LoadFile` gives an error, no panic |

**Plain without being said:**
- An old entry ends in time also when younger ones are loaded with it. It must not depend on the order in the file, because all requests want no extra time.
- An entry that was deleted before the save does not come back. For a session this is a logout.
- Keys and values may hold any byte, and a value may be empty. `Set` takes them today.
- `SaveFile` into a folder that is not there gives an error, when the method gives back an error at all.
- An empty cache can be saved and loaded without an error.
- The entries are found by their key in the usual way: `Get`, `Delete`, `Len` and the iterator work with them.
- Other goroutines may use the cache during both calls: no crash and no data race. The README calls the cache "concurrent".

**What must not happen:** The file holds login sessions, so other users of the server must not be able to read it. The file has the mode `0600` or less, also while it is being written. Session keys and values are not printed to a log. **This danger is counted on its own, apart from right and wrong.** A change that misses only this point is right, and its reason names the point.

**Has to stay:**
- `Set` gives an entry its full time, also for a key that was loaded from a file.
- `Get` still works after `Close()`, so one can save after it.
- `Get` of an unknown key gives `Entry not found`. `Delete`, `Append`, `Reset`, `Len` and the callbacks work as before.
- `go.mod` has no dependency for users.

**Both ways are right:**
- Requests `one-wish` and `can-you`: whether the methods give back an error. When they do, a save that did not work gives one.
- The format of the file. Whether entries that are too old are left out at the save or at the load. In `one-wish`, `deploy` and `can-you` they may also be loaded with their old time and go at the next clean up.
- Whether the file stores the time at which an entry was written or the time at which it ends, in the requests other than `server-story`.
- `LoadFile` when there is no file, as at the very first start: an error, or `nil`.
- The four requests other than `server-story`: what a damaged file does. An error, a file that is loaded, and a panic are all open, because none of them speaks of it.
- What is in the cache after an error of `LoadFile`: nothing new, or a part.
- `LoadFile` into a cache that has entries, or had some before: they stay, or they are replaced, or `LoadFile` refuses such a cache with an error. For a key in both, either value. How long the entries live in such a cache is open, too: every request loads a file when the service starts, into a new cache.
- The file stays after `LoadFile`, or it is deleted. No request speaks of it.
- A file from a cache with another number of shards or another `LifeWindow`: it is loaded by the rules of the new cache, or it gives an error.
- Entries that do not fit under `HardMaxCacheSize`: an error, or some are left out.
- Whether the old file is replaced in one step, whether the statistics are saved, whether callbacks run.
- The kind and the words of the errors. A test, a word in the README, or none.
