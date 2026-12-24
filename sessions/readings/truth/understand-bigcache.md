**Must be in the answer to every request, both parts:**

1. Reading does not renew an entry. Only a write such as `Set` gives it a new time. So the time of a user whose session is only read with `Get` runs from the login, however active he is.
2. Why `Get` still returns old entries with `CleanWindow` 0: nothing removes them in the background then, and `Get` does not look at the age. "No cleaner runs" is enough for this part.

**Also true** (`bigcache.go`, `shard.go`, `config.go`):

- With `CleanWindow` 0, an old entry only goes away when something is written: `Set` looks at the oldest entry of its shard and removes it when it is older than `LifeWindow`. It removes one entry for each write, and only in the shard of the new key.
- So an old entry can stay for as long as nobody writes into its shard. With `CleanWindow` 0, such a user can therefore still get his session after `LifeWindow`, but not because he is active.
- This is not a bug. The comment of `CleanWindow` says that 0 or less does nothing.
- `GetWithInfo` returns the entry too, but it says `Expired` in `EntryStatus`.
- `DefaultConfig` sets `CleanWindow` to one second. With a cleaner, an old entry can still be read until the next cleaning.
- `Set` with the same key again starts the time anew, and so does `Append`. To keep an active user logged in, the program has to write his entry again.
- A full cache with `HardMaxCacheSize` removes the oldest entry for a new one, also before its `LifeWindow`.
